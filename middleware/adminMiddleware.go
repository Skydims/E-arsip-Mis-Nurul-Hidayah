package middleware

import (
	"net/http"

	"e-arsip-rsa/utils"

	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc {

	return func(c *gin.Context) {

		role := c.GetString("role")

		if !utils.IsAdminRole(role) {

			c.JSON(http.StatusForbidden, gin.H{
				"message": "Akses hanya untuk Administrator",
			})

			c.Abort()
			return
		}

		c.Next()
	}
}
