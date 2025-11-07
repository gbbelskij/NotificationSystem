package storage

import (
	"context"
	"fmt"
	"notification/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (s *Storage) SaveNotification(
	ctx context.Context,
	notificationId uuid.UUID,
	userId uuid.UUID,
	content string,
	sendingTime time.Time,
) error {
	const op = "repository.storage.SaveNotification"

	_, err := s.conn.Exec(
		ctx,
		`INSERT INTO notifications(notification_id, user_id, content, sending_time) VALUES($1, $2, $3, $4)`,
		notificationId, userId, content, sendingTime,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) GetNotification(
	ctx context.Context,
	notificationId string,
) (domain.Notification, error) {
	const op = "repository.storage.Notification"

	var notification domain.Notification
	err := s.conn.QueryRow(
		ctx,
		`SELECT notification_id, user_id, content, sending_time, updated_at, created_at FROM notifications WHERE notification_id = $1`,
		notificationId,
	).Scan(&notification.NotificationID, &notification.UserID, &notification.Content, &notification.SendingTime, &notification.UpdatedAt, &notification.CreatedAt)
	if err != nil {
		return domain.Notification{}, fmt.Errorf("%s: %w", op, err)
	}

	return notification, nil
}
