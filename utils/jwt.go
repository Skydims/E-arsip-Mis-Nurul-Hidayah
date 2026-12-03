package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("earsip-rsa-secret-key")

func init() {
	if envSecret := os.Getenv("JWT_SECRET"); envSecret != "" {
		SecretKey = []byte(envSecret)
	}
}

type JWTClaims struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(
	id uint,
	username string,
	role string,
) (string, error) {

	claims := JWTClaims{
		ID:       id,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(24 * time.Hour),
			),
			IssuedAt: jwt.NewNumericDate(
				time.Now(),
			),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	tokenString, err := token.SignedString(
		SecretKey,
	)

	if err != nil {
		return "", err
	}

	return tokenString, nil
}