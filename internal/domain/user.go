package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	Email          string    `json:"email" db:"email"`
	PasswordHash   string    `json:"password_hash" db:"password_hash"`
	TelegramChatID string    `json:"telegram_chat_id" db:"telegram_chat_id"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}
