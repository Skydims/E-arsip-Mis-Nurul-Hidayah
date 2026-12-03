package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"e-arsip-rsa/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// ======================================================
// WHITE-BOX TEST — JWTAuth Middleware
// middleware/jwtMiddleware.go
// ======================================================

// helper: buat token valid untuk testing
func makeValidToken(t *testing.T) string {
	t.Helper()
	token, err := utils.GenerateToken(1, "testuser", "user")
	if err != nil {
		t.Fatalf("Gagal buat token: %v", err)
	}
	return token
}

// helper: buat token expired untuk testing
func makeExpiredToken(t *testing.T) string {
	t.Helper()
	claims := &utils.JWTClaims{
		ID:       1,
		Username: "testuser",
		Role:     "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // sudah expired
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(utils.SecretKey)
	if err != nil {
		t.Fatalf("Gagal buat expired token: %v", err)
	}
	return tokenString
}

func setupJWTRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", JWTAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})
	return r
}

// TC-JWT-MW-01
// Path normal: token valid harus bisa akses endpoint
func TestJWTAuth_ValidToken(t *testing.T) {

	r := setupJWTRouter()
	token := makeValidToken(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Token valid seharusnya 200, dapat: %d", w.Code)
	}
}

// TC-JWT-MW-02
// Branch: tidak ada header Authorization harus 401
func TestJWTAuth_NoToken(t *testing.T) {

	r := setupJWTRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Tanpa token seharusnya 401, dapat: %d", w.Code)
	}
}

// TC-JWT-MW-03
// Branch: token expired harus 401
func TestJWTAuth_ExpiredToken(t *testing.T) {

	r := setupJWTRouter()
	token := makeExpiredToken(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Token expired seharusnya 401, dapat: %d", w.Code)
	}
}

// TC-JWT-MW-04
// Branch: token dengan signature salah harus 401
func TestJWTAuth_WrongSignature(t *testing.T) {

	r := setupJWTRouter()

	// Buat token dengan secret berbeda
	claims := &utils.JWTClaims{
		ID:       1,
		Username: "hacker",
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	fakeToken, _ := token.SignedString([]byte("secret-palsu"))

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+fakeToken)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Token signature salah seharusnya 401, dapat: %d", w.Code)
	}
}

// TC-JWT-MW-05
// Branch: token string acak/tidak valid harus 401
func TestJWTAuth_RandomString(t *testing.T) {

	r := setupJWTRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer ini.bukan.token")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Token tidak valid seharusnya 401, dapat: %d", w.Code)
	}
}

// TC-JWT-MW-06
// Statement: claims (userID, username, role) harus ter-set di context setelah auth
func TestJWTAuth_ClaimsSetInContext(t *testing.T) {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	var capturedUserID uint
	var capturedUsername string
	var capturedRole string

	r.GET("/protected", JWTAuth(), func(c *gin.Context) {
		capturedUserID = c.GetUint("userID")
		capturedUsername = c.GetString("username")
		capturedRole = c.GetString("role")
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token, _ := utils.GenerateToken(42, "dimas", "admin")

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if capturedUserID != 42 {
		t.Errorf("userID di context seharusnya 42, dapat: %d", capturedUserID)
	}
	if capturedUsername != "dimas" {
		t.Errorf("username di context seharusnya 'dimas', dapat: %s", capturedUsername)
	}
	if capturedRole != "admin" {
		t.Errorf("role di context seharusnya 'admin', dapat: %s", capturedRole)
	}
}
