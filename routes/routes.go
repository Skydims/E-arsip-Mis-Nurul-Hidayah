package routes

import (
	"e-arsip-rsa/controllers"
	"e-arsip-rsa/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	// ==================================================
	// PUBLIC PAGE
	// ==================================================

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "login.html", nil)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// ==================================================
	// PAGE
	// ==================================================

	r.GET("/dashboard", func(c *gin.Context) {
		c.HTML(200, "dashboard.html", nil)
	})

	r.GET("/dokumen", func(c *gin.Context) {
		c.HTML(200, "dokumen.html", nil)
	})

	r.GET("/users", func(c *gin.Context) {
		c.HTML(200, "users.html", nil)
	})

	// ==================================================
	// LOGIN
	// ==================================================

	r.POST("/login", controllers.Login)

	// ==================================================
	// PROTECTED API
	// ==================================================

	api := r.Group("/api")
	api.Use(middleware.JWTAuth())

	// ==================================================
	// PROFILE
	// ==================================================

	api.GET("/profile", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"userID":   c.GetUint("userID"),
			"username": c.GetString("username"),
			"role":     c.GetString("role"),
		})

	})

	// ==================================================
	// DOCUMENT
	// Semua user boleh:
	// - melihat
	// - upload (otomatis terenkripsi)
	// - download (user: hanya yang sudah terdekripsi; admin: bisa langsung file .enc)
	// ==================================================

	api.GET(
		"/documents",
		controllers.GetDocuments,
	)

	api.GET(
		"/documents/:id",
		controllers.GetDocumentByID,
	)

	api.POST(
		"/documents/upload",
		controllers.UploadDocument,
	)

	api.GET(
		"/documents/download/:id",
		controllers.DownloadDocument,
	)

	// ==================================================
	// ENCRYPT (RE-ENCRYPT), DECRYPT & DELETE DOCUMENT
	// ADMINISTRATOR ONLY
	// ==================================================

	admin := api.Group("/")
	admin.Use(middleware.AdminOnly())

	admin.POST(
		"/documents/encrypt/:id",
		controllers.EncryptDocument,
	)

	admin.POST(
		"/documents/decrypt/:id",
		controllers.DecryptDocument,
	)

	admin.DELETE(
		"/documents/:id",
		controllers.DeleteDocument,
	)

	// ==================================================
	// DASHBOARD
	// ==================================================

	api.GET(
		"/dashboard",
		controllers.DashboardStats,
	)

	// ==================================================
	// USER MANAGEMENT
	// ADMINISTRATOR ONLY
	// ==================================================

	admin.GET(
		"/users",
		controllers.GetUsers,
	)

	admin.POST(
		"/users",
		controllers.CreateUser,
	)

	admin.PUT(
		"/users/:id",
		controllers.UpdateUser,
	)

	admin.DELETE(
		"/users/:id",
		controllers.DeleteUser,
	)
}
