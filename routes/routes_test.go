package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"e-arsip-rsa/utils"

	"github.com/gin-gonic/gin"
)

func TestDecryptAndUsersRoutes_ForbiddenForUserRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetupRoutes(r)

	userToken, err := utils.GenerateToken(2, "biasa", "User")
	if err != nil {
		t.Fatalf("Gagal generate token user: %v", err)
	}

	endpoints := []struct {
		method string
		path   string
	}{
		{"POST", "/api/documents/encrypt/1"},
		{"POST", "/api/documents/decrypt/1"},
		{"GET", "/api/users"},
		{"DELETE", "/api/documents/1"},
	}

	for _, ep := range endpoints {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(ep.method, ep.path, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s untuk role User seharusnya 403, dapat %d", ep.method, ep.path, w.Code)
		}
	}
}
