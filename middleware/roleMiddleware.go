package middleware

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("earsip-rsa-secret")

func GenerateToken(
	id uint,
	username string,
	role string,
) (string, error) {

	claims := jwt.MapClaims{
		"id":       id,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(SecretKey)
}