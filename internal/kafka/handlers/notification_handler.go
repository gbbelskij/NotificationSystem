package kafka_handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"notification/internal/repository/storage"
	"notification/internal/service"

	"log/slog"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type NotificationHandler struct {
	log     *slog.Logger
	service *service.NotificationService
	topic   string
}

func NewNotificationHandler(
	log *slog.Logger,
	storage *storage.Storage,
	topic string,
) *NotificationHandler {
	return &NotificationHandler{
		log:     log,
		service: service.NewNotificationService(storage),
		topic:   topic,
	}
}

func (h *NotificationHandler) Topic() string {
	return h.topic
}

type NotificationMessage struct {
	UserID  uuid.UUID `json:"user_id"`
	Message string    `json:"message"`
	Type    string    `json:"type"`
}

func (h *NotificationHandler) Handle(ctx context.Context, msg kafka.Message) error {
	h.log.Info("processing notification",
		"partition", msg.Partition,
		"offset", msg.Offset,
	)

	var notification NotificationMessage
	if err := json.Unmarshal(msg.Value, &notification); err != nil {
		return fmt.Errorf("failed to unmarshal notification: %w", err)
	}

	if notification.UserID == uuid.Nil {
		return fmt.Errorf("user_id is required")
	}

	if err := h.service.ProcessNotification(ctx, &notification); err != nil {
		return fmt.Errorf("failed to process notification: %w", err)
	}

	h.log.Info("notification processed successfully",
		"user_id", notification.UserID,
		"type", notification.Type,
	)

	return nil
}
