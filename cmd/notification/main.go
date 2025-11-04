package main

import (
	"context"
	"log/slog"
	"net/http"
	"notification/internal/config"
	"notification/internal/http/handlers/auth"
	"notification/internal/http/handlers/registration"
	"notification/internal/http/middlewares"
	"notification/internal/kafka"
	"notification/internal/logger"
	"notification/internal/repository/storage"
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

	producer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	defer producer.Close()
	log.Info("kafka producer initialized",
		"brokers", cfg.Kafka.Brokers,
		"topic", cfg.Kafka.Topic)

	consumer := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID)
	defer consumer.Close()
	log.Info("kafka consumer initialized",
		"topic", cfg.Kafka.Topic,
		"group_id", cfg.Kafka.GroupID)

	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	// go func() {
	// 	log.Info("starting kafka consumer")
	// 	notific_handler := kafka_handlers.NewNotificationHandler(log, storage, TopicNotifications)
	// 	if err := consumer.Consume(ctx, notific_handler.Handle); err != nil {
	// 		if !errors.Is(err, context.Canceled) {
	// 			log.Error("kafka consumer error", logger.Err(err))
	// 		}
	// 	}
	// }()

	router := gin.Default()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	router.POST("/registration", registration.Handle(ctx, log, storage))
	router.GET("/auth", auth.Handle(ctx, log, storage, cfg))

	protected := router.Group("/protected")
	{
		protected.Use(middlewares.JWTAuthMiddleware(cfg.JWTSecret, rdb))
	}

	srv := &http.Server{
		Addr:    cfg.Address,
		Handler: router,
	}

	// Канал для ошибок из горутины сервера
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
