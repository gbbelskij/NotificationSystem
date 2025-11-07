package domain

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	NotificationID uuid.UUID `json:"notification_id" db:"notification_id"`
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	Content        string    `json:"content" db:"content"`
	SendingTime    time.Time `json:"sending_time" db:"sending_time"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}
