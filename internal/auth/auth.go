package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Секретный ключ для подписи токена (в реальном проекте нужно хранить безопасно)
var jwtSecret = []byte("verysecretkey")

// GenerateJWT создает JWT с userID и сроком действия 1 час
func GenerateJWT(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	return token.SignedString(jwtSecret)
}
