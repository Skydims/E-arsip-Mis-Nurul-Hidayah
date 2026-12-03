package controllers

import (
	"e-arsip-rsa/config"
	"e-arsip-rsa/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context) {

	var users []models.User

	config.DB.Find(&users)

	c.JSON(
		http.StatusOK,
		users,
	)
}

func CreateUser(c *gin.Context) {

	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message": err.Error(),
			},
		)

		return
	}

	config.DB.Create(&user)

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "User berhasil ditambahkan",
			"data":    user,
		},
	)
}

func UpdateUser(c *gin.Context) {

	id := c.Param("id")

	var user models.User

	if err := config.DB.First(
		&user,
		id,
	).Error; err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"message": "User tidak ditemukan",
			},
		)

		return
	}

	var input models.User

	c.ShouldBindJSON(&input)

	user.Nama = input.Nama
	user.Username = input.Username
	if input.Password != "" {
    user.Password = input.Password
}
	user.Role = input.Role

	config.DB.Save(&user)

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "User berhasil diupdate",
			"data":    user,
		},
	)
}

func DeleteUser(c *gin.Context) {

	id := c.Param("id")

	var user models.User

	if err := config.DB.First(
		&user,
		id,
	).Error; err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"message": "User tidak ditemukan",
			},
		)

		return
	}

	config.DB.Delete(&user)

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "User berhasil dihapus",
		},
	)
}