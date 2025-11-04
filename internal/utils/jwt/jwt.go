package utilsJWT

import (
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

func CreateJWT(secretKey string, user_id string) (string, error) {
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"user_id": user_id,
		"jti":     jti,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
