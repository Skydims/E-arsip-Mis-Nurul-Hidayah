package controllers

import (
	"e-arsip-rsa/config"
	"e-arsip-rsa/models"
	"e-arsip-rsa/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(c *gin.Context) {

	var request LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format request salah",
		})

		return
	}

	var user models.User

	err := config.DB.
		Where("username = ?", request.Username).
		First(&user).Error

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "User tidak ditemukan",
		})

		return
	}

	if user.Password != request.Password {

		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Password salah",
		})

		return
	}

	token, err := utils.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal membuat token",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   token,
		"user":    user,
	})
}