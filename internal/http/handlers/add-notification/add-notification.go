package addNotification

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	mykafka "notification/internal/kafka"
	"notification/internal/logger"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Request struct {
	Content     string    `json:"content"`
	SendingTime time.Time `json:"sending_time"`
}

type NotificationSaver interface {
	SaveNotification(ctx context.Context, notificationId uuid.UUID, userId uuid.UUID, content string, sending_time time.Time) error
}

func Handle(
	ctx context.Context,
	log *slog.Logger,
	notificationSaver NotificationSaver,
	producer *mykafka.Producer,
	topic string,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Request

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error("Invalid request", logger.Err(err))
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
			return
		}

		parsedUserId, err := ParseUserId(c, log)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "failed to parse UserId"})
			return
		}

		notificationId, err := uuid.NewUUID()
		if err != nil {
			log.Error("failed to create uuid")
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create uuid"})
			return
		}
		err = notificationSaver.SaveNotification(ctx, notificationId, parsedUserId, req.Content, req.SendingTime)
		if err != nil {
			log.Error("failed to save notification")
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to save notification"})
			return
		}
		log.Info("saved notification successfully")

		err = producer.SendNotification(topic, notificationId.String(), req.SendingTime)
		if err != nil {
			log.Error("failed to send notification")
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to send notification"})
			return
		}

		log.Info("sent notification successfully")
		c.JSON(http.StatusOK, gin.H{"message": "notification saved and sent successfully"})
	}
}

func ParseUserId(c *gin.Context, log *slog.Logger) (uuid.UUID, error) {
	userId, ok := c.Get("user_id")
	if !ok {
		log.Info("no user id")
		c.JSON(http.StatusUnauthorized, gin.H{"message": "no user id"})
		return uuid.Nil, fmt.Errorf("no user id")
	}
	stringUserId, ok := userId.(string)
	if !ok {
		log.Error("invalid userId")
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid userId"})
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	parsedUserId, err := uuid.Parse(stringUserId)
	if err != nil {
		log.Error("invalid uuid")
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid uuid"})
		return uuid.Nil, err
	}
	return parsedUserId, nil
}
