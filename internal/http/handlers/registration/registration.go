package registration

import (
	"context"
	"log/slog"
	"net/http"
	"notification/internal/logger"
	utils "notification/internal/utils/hash"

	"github.com/gin-gonic/gin"
)

type Request struct {
	Email          string `json:"email" env-required:"true"`
	Password       string `json:"password" env-required:"true"`
	TelegramChatId string `json:"telegram_chat_id" env-required:"true"`
}

type UserSaver interface {
	SaveUser(ctx context.Context, email string, password_hash string, tg_chat_id string) error
}

func Handle(ctx context.Context, log *slog.Logger, userSaver UserSaver) gin.HandlerFunc {
	return func(c *gin.Context) {

		var req Request
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error("Invalid request", logger.Err(err))
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
			return
		}

		log.Info("request body decoded successfully")

		password_hash, err := utils.HashPassword(req.Password)
		if err != nil {
			log.Error("failed to create password hash", logger.Err(err))
			c.JSON(http.StatusBadRequest, gin.H{"message": "failed to create password hash"})
			return
		}

		err = userSaver.SaveUser(ctx, req.Email, string(password_hash), req.TelegramChatId)
		if err != nil {
			log.Error("failed to save user", logger.Err(err))
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to save user"})
			return
		}

		log.Info("user saved successfully")
		c.JSON(http.StatusOK, gin.H{"message": "user saved successfully"})
	}
}
