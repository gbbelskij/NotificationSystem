package main

import (
	"context"
	"errors"
	"notification/internal/config"
	"notification/internal/kafka"
	kafka_handlers "notification/internal/kafka/handlers"
	"notification/internal/logger"
	"notification/internal/repository/storage"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

const TopicNotifications = "notifications"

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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Info("starting kafka consumer")
		notific_handler := kafka_handlers.NewNotificationHandler(log, storage, TopicNotifications)
		if err := consumer.Consume(ctx, notific_handler.Handle); err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Error("kafka consumer error", logger.Err(err))
			}
		}
	}()

	// router := gin.Default()

}
