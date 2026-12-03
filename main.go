package main

import (
	"log"
	"os"

	"e-arsip-rsa/config"
	"e-arsip-rsa/models"
	"e-arsip-rsa/routes"
	"e-arsip-rsa/utils"

	"github.com/gin-gonic/gin"
)

// ensureStorageAndKeys memastikan folder upload tersedia dan pasangan kunci RSA
// otomatis dibuat jika belum ada (berguna saat pertama kali deploy ke Railway).
func ensureStorageAndKeys() {
	os.MkdirAll(utils.StoragePath("uploads", "original"), 0755)
	os.MkdirAll(utils.StoragePath("uploads", "encrypted"), 0755)

	privPath := utils.StoragePath("keys", "private.pem")
	pubPath := utils.StoragePath("keys", "public.pem")

	_, errPriv := os.Stat(privPath)
	_, errPub := os.Stat(pubPath)

	if errPriv != nil || errPub != nil {
		log.Println("Kunci RSA belum ditemukan, membuat pasangan kunci RSA baru...")
		if err := utils.GenerateAndSaveKeys(); err != nil {
			panic("Gagal membuat kunci RSA: " + err.Error())
		}
		log.Println("Kunci RSA berhasil dibuat")
	}
}

// seedDefaultAdmin membuat akun administrator default jika tabel users masih kosong.
func seedDefaultAdmin() {
	var count int64
	if err := config.DB.Model(&models.User{}).Count(&count).Error; err != nil {
		log.Println("Gagal memeriksa tabel users:", err)
		return
	}

	if count == 0 {
		username := os.Getenv("ADMIN_USERNAME")
		if username == "" {
			username = "admin"
		}
		password := os.Getenv("ADMIN_PASSWORD")
		if password == "" {
			password = "admin123"
		}

		admin := models.User{
			Nama:     "Administrator",
			Username: username,
			Password: password,
			Role:     "Administrator",
		}

		if err := config.DB.Create(&admin).Error; err != nil {
			log.Println("Gagal membuat user admin default:", err)
			return
		}
		log.Printf("Akun admin default dibuat (username: %s)\n", username)
	}
}

func main() {

	config.ConnectDB()

	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Dokumen{},
	)

	if err != nil {
		panic("Gagal melakukan migrasi database: " + err.Error())
	}

	ensureStorageAndKeys()
	seedDefaultAdmin()

	r := gin.Default()
	r.LoadHTMLGlob("views/*")

	r.Static("/assets", "./assets")
	r.Static("/uploads", utils.StoragePath("uploads"))

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
