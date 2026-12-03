package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// buildDSN menyusun Data Source Name (DSN) MySQL dari environment variable Railway
// (MYSQL_URL atau MYSQLHOST/MYSQLPORT/MYSQLUSER/MYSQLPASSWORD/MYSQLDATABASE),
// atau fallback ke konfigurasi lokal jika dijalankan di komputer sendiri.
func buildDSN() string {
	if rawURL := os.Getenv("MYSQL_URL"); rawURL != "" {
		if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
			user := parsed.User.Username()
			pass, _ := parsed.User.Password()
			dbName := strings.TrimPrefix(parsed.Path, "/")
			return fmt.Sprintf(
				"%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
				user, pass, parsed.Host, dbName,
			)
		}
	}

	if host := os.Getenv("MYSQLHOST"); host != "" {
		port := os.Getenv("MYSQLPORT")
		if port == "" {
			port = "3306"
		}
		user := os.Getenv("MYSQLUSER")
		if user == "" {
			user = "root"
		}
		pass := os.Getenv("MYSQLPASSWORD")
		dbName := os.Getenv("MYSQLDATABASE")
		if dbName == "" {
			dbName = "railway"
		}
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			user, pass, host, port, dbName,
		)
	}

	// Fallback konfigurasi lokal
	return "root:@tcp(127.0.0.1:3306)/earsip_rsa?charset=utf8mb4&parseTime=True&loc=Local"
}

func ConnectDB() {
	dsn := buildDSN()

	var database *gorm.DB
	var err error

	// Coba koneksi beberapa kali untuk mengantisipasi database yang baru bangun/booting di Railway
	for attempt := 1; attempt <= 5; attempt++ {
		database, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Percobaan koneksi database ke-%d gagal: %v", attempt, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Database gagal terkoneksi: ", err)
	}

	DB = database
	log.Println("Database berhasil terkoneksi")
}
