package mykafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Consumer struct {
	consumer *kafka.Consumer
}

func NewConsumer(brokers string, groupID string, topics []string) (*Consumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": brokers,
		"group.id":          groupID,
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer: %w", err)
	}

	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to subscribe to topics: %w", err)
	}

	return &Consumer{consumer: c}, nil
}

func (c *Consumer) ReadMessages(ctx context.Context) {
	log.Println("Starting to consume messages...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Context cancelled, stopping consumer")
			return
		default:
			msg, err := c.consumer.ReadMessage(1 * time.Second)
			if err != nil {
				if kafkaErr, ok := err.(kafka.Error); ok && kafkaErr.Code() == kafka.ErrTimedOut {
					continue
				}
				log.Printf("Consumer error: %v\n", err)
				continue
			}

			c.handleMessage(msg)
		}
	}
}

func (c *Consumer) handleMessage(msg *kafka.Message) {
	log.Printf("Received message from topic %s [partition %d] at offset %d\n",
		*msg.TopicPartition.Topic,
		msg.TopicPartition.Partition,
		msg.TopicPartition.Offset)

	log.Printf("Key: %s\n", string(msg.Key))
	log.Printf("Value: %s\n", string(msg.Value))

	var notification NotificationMessage
	if err := json.Unmarshal(msg.Value, &notification); err != nil {
		log.Printf("Failed to unmarshal message: %v\n", err)
		return
	}

	log.Printf("Parsed notification: ID=%s, SendTime=%s\n",
		notification.NotificationID,
		notification.SendingTime.Format(time.RFC3339))
}

func (c *Consumer) Close() error {
	return c.consumer.Close()
}
