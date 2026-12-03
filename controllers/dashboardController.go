package controllers

import (
	"e-arsip-rsa/config"
	"e-arsip-rsa/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func DashboardStats(c *gin.Context) {

	var totalUser int64
	var totalDokumen int64
	var totalDokumenEnkripsi int64
	var totalDokumenDekripsi int64

	// ==========================================
	// TOTAL USER
	// ==========================================

	if err := config.DB.
		Model(&models.User{}).
		Count(&totalUser).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghitung total user",
		})

		return
	}

	// ==========================================
	// TOTAL DOKUMEN
	// ==========================================

	if err := config.DB.
		Model(&models.Dokumen{}).
		Count(&totalDokumen).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghitung total dokumen",
		})

		return
	}

	// ==========================================
	// TOTAL DOKUMEN TERENKRIPSI
	// ==========================================

	if err := config.DB.
		Model(&models.Dokumen{}).
		Where("status = ?", "terenkripsi").
		Count(&totalDokumenEnkripsi).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghitung total dokumen terenkripsi",
		})

		return
	}

	// ==========================================
	// TOTAL DOKUMEN TERDEKRIPSI
	// ==========================================

	if err := config.DB.
		Model(&models.Dokumen{}).
		Where("status = ?", "terdekripsi").
		Count(&totalDokumenDekripsi).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghitung total dokumen terdekripsi",
		})

		return
	}

	// ==========================================
	// RESPONSE
	// ==========================================

	c.JSON(http.StatusOK, gin.H{

		"total_user": totalUser,

		"total_dokumen_asli": totalDokumen,

		"total_dokumen_enkripsi": totalDokumenEnkripsi,

		"total_dokumen_dekripsi": totalDokumenDekripsi,
	})
}
