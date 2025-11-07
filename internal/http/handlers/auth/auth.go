package auth

import (
	"context"
	"log/slog"
	"net/http"
	"notification/internal/config"
	"notification/internal/domain"
	"notification/internal/logger"
	utilsHash "notification/internal/utils/hash"
	utilsJWT "notification/internal/utils/jwt"

	"github.com/gin-gonic/gin"
)

type Request struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserGetter interface {
	GetUser(ctx context.Context, email string) (domain.User, error)
}

func Handle(ctx context.Context, log *slog.Logger, userGetter UserGetter, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Request

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error("Invalid request", logger.Err(err))
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
			return
		}
		log.Info("request decoded successfully")
		log.Info(req.Email)

		user, err := userGetter.GetUser(ctx, req.Email)
		if err != nil {
			log.Error("failed to find user", logger.Err(err))
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to find user"})
			return
		}
		log.Info("user found successfully")

		shoud_pass, err := utilsHash.CheckPassword(user.PasswordHash, req.Password)
		if err != nil || !shoud_pass {
			log.Error("Invalid password", logger.Err(err))
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid password"})
			return
		}

		err = SetJwt(c, cfg.JWTSecret, user.UserID.String())
		if err != nil {
			log.Info("Failed to create jwt")
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create jwt"})
			return
		}

		log.Info("authenticated successfully")
		c.JSON(http.StatusOK, gin.H{"message": "authenticated successfully"})
	}
}

func SetJwt(c *gin.Context, secretKey string, user_id string) error {
	jwt_token, err := utilsJWT.CreateJWT(secretKey, user_id)
	if err != nil {
		return err
	}

	c.SetCookie(
		"jwt_token",
		jwt_token,
		60*60*24,
		"/",
		"",
		false,
		true,
	)

	return nil
}
