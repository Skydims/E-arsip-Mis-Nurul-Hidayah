package middleware

import (
	"e-arsip-rsa/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth() gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Token tidak ditemukan",
			})

			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(
			authHeader,
			"Bearer ",
		)

		claims := &utils.JWTClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				return utils.SecretKey, nil
			},
		)

		if err != nil {

			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Token tidak valid",
				"error":   err.Error(),
			})

			c.Abort()
			return
		}

		if !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Token tidak valid",
			})

			c.Abort()
			return
		}

		c.Set("userID", claims.ID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}