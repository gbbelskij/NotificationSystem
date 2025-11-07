package storage

import (
	"context"
	"fmt"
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
