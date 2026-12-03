package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// ======================================================
// WHITE-BOX TEST — AdminOnly Middleware
// middleware/adminMiddleware.go
// ======================================================

func setupAdminRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/test", AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})
	return r
}

// TC-ADMIN-01
// Path normal: role "admin" harus bisa akses
func TestAdminOnly_RoleAdmin(t *testing.T) {

	r := gin.New()
	gin.SetMode(gin.TestMode)

	r.GET("/test", func(c *gin.Context) {
		c.Set("role", "admin")
		c.Next()
	}, AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Role admin seharusnya 200, dapat: %d", w.Code)
	}
}

// TC-ADMIN-02
// Branch: role "administrator" (huruf besar/kecil) harus bisa akses
func TestAdminOnly_RoleAdministrator(t *testing.T) {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		c.Set("role", "Administrator")
		c.Next()
	}, AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Role Administrator seharusnya 200, dapat: %d", w.Code)
	}
}

// TC-ADMIN-03
// Branch: role "user" harus ditolak (403)
func TestAdminOnly_RoleUser(t *testing.T) {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		c.Set("role", "user")
		c.Next()
	}, AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Role user seharusnya 403, dapat: %d", w.Code)
	}
}

// TC-ADMIN-04
// Branch: role kosong harus ditolak (403)
func TestAdminOnly_RoleEmpty(t *testing.T) {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		c.Set("role", "")
		c.Next()
	}, AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Role kosong seharusnya 403, dapat: %d", w.Code)
	}
}

// TC-ADMIN-05
// Branch: role dengan spasi di depan/belakang harus tetap dikenali
func TestAdminOnly_RoleWithSpaces(t *testing.T) {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test", func(c *gin.Context) {
		c.Set("role", "  admin  ")
		c.Next()
	}, AdminOnly(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Role 'admin' dengan spasi seharusnya 200, dapat: %d", w.Code)
	}
}
