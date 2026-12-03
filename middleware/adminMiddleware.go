package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc {

	return func(c *gin.Context) {

		role := c.GetString("role")

		// Normalisasi role agar
		// "admin", "Admin", dan "Administrator"
		// tetap dikenali sebagai administrator.
		role = strings.ToLower(strings.TrimSpace(role))

		if role != "admin" && role != "administrator" {

			c.JSON(http.StatusForbidden, gin.H{
				"message": "Akses hanya untuk Administrator",
			})

			c.Abort()
			return
		}

		c.Next()
	}
}