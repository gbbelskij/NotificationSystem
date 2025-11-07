package main

import (
	"context"
	"log/slog"
	"net/http"
	"notification/internal/config"
	addNotification "notification/internal/http/handlers/add-notification"
	"notification/internal/http/handlers/auth"
	"notification/internal/http/handlers/registration"
	"notification/internal/http/middlewares"
	mykafka "notification/internal/kafka"
	"notification/internal/logger"
	"notification/internal/repository/storage"
	"notification/internal/service"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const TopicNotifications = "notifications-topic"

func main() {

	os.Setenv("CONFIG_PATH", "./config/local.yaml")
	cfg := config.MustLoad()

	log := logger.SetUpLogger(cfg.Env)
	log.Info("logger started successfully")

	dbCtx, dbCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dbCancel()

	storage, err := storage.New(dbCtx, cfg.PostgresConnString)
	if err != nil {
		log.Error("failed to connect to db", logger.Err(err))
		os.Exit(1)
	}
	defer storage.Close()
	log.Info("database started successfully")

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddress,
		DB:   0,
	})
	defer rdb.Close()

	producer, err := mykafka.NewProducer(cfg.Brokers[0])
	if err != nil {
		log.Error("Failed to create producer", logger.Err(err))
		os.Exit(1)
	}
	defer producer.Close()

	consumer, err := mykafka.NewConsumer(cfg.Brokers[0], cfg.GroupID, []string{cfg.Topic})
	if err != nil {
		log.Error("Failed to create consumer", logger.Err(err))
		os.Exit(1)
	}
	defer consumer.Close()

	tg_client, err := service.NewClient(cfg.BotToken)
	if err != nil {
		log.Error("Failed to create tg client", logger.Err(err))
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	go consumer.ReadMessages(ctx, tg_client, storage)

	router := gin.Default()

	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	router.POST("/registration", registration.Handle(ctx, log, storage))
	router.GET("/auth", auth.Handle(ctx, log, storage, cfg))

	protected := router.Group("/protected")
	{
		protected.Use(middlewares.JWTAuthMiddleware(cfg.JWTSecret, rdb))
		protected.POST("/notification", addNotification.Handle(ctx, log, storage, producer, cfg.Topic))
	}

	srv := &http.Server{
		Addr:    cfg.Address,
		Handler: router,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Info("starting server", slog.String("address", cfg.Address))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("failed to start server", logger.Err(err))
			serverErrors <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Ждём либо сигнала, либо ошибки из горутины
	select {
	case sig := <-stop:
		log.Info("received signal", slog.String("signal", sig.String()))
	case err := <-serverErrors:
		log.Error("server error received", logger.Err(err))
		os.Exit(1)
	}

	log.Info("initiating graceful shutdown")

	// КРИТИЧНО: используем контекст с таймаутом
	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown error", logger.Err(err))
	}

	log.Info("server stopped gracefully")
}
