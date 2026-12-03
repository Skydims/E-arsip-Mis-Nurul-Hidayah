package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ======================================================
// WHITE-BOX TEST — GenerateToken & JWTClaims
// utils/jwt.go
// ======================================================

// TC-JWT-01
// Path normal: GenerateToken harus menghasilkan token string tidak kosong
func TestGenerateToken_Normal(t *testing.T) {

	tokenString, err := GenerateToken(1, "admin", "admin")

	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	if tokenString == "" {
		t.Error("Token string tidak boleh kosong")
	}
}

// TC-JWT-02
// Statement: Token yang dihasilkan harus bisa di-parse dan claims-nya benar
func TestGenerateToken_ClaimsCorrect(t *testing.T) {

	userID := uint(5)
	username := "dimas"
	role := "admin"

	tokenString, err := GenerateToken(userID, username, role)

	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims := &JWTClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return SecretKey, nil
		},
	)

	if err != nil {
		t.Fatalf("Parse token gagal: %v", err)
	}

	if !token.Valid {
		t.Error("Token seharusnya valid")
	}

	if claims.ID != userID {
		t.Errorf("ID tidak sesuai. Expected: %d, Got: %d", userID, claims.ID)
	}

	if claims.Username != username {
		t.Errorf("Username tidak sesuai. Expected: %s, Got: %s", username, claims.Username)
	}

	if claims.Role != role {
		t.Errorf("Role tidak sesuai. Expected: %s, Got: %s", role, claims.Role)
	}
}

// TC-JWT-03
// Branch: Token harus expired dalam 24 jam (tidak lebih dari 25 jam)
func TestGenerateToken_ExpiryTime(t *testing.T) {

	tokenString, err := GenerateToken(1, "user", "user")

	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims := &JWTClaims{}

	jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return SecretKey, nil
		},
	)

	expiry := claims.ExpiresAt.Time
	now := time.Now()

	diff := expiry.Sub(now)

	if diff < 23*time.Hour || diff > 25*time.Hour {
		t.Errorf("Expiry token tidak sesuai. Expected ~24 jam, Got: %.2f jam", diff.Hours())
	}
}

// TC-JWT-04
// Branch: token dengan secret key salah harus gagal diparse
func TestParseToken_WrongSecret(t *testing.T) {

	tokenString, err := GenerateToken(1, "user", "user")

	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims := &JWTClaims{}

	_, err = jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return []byte("secret-yang-salah"), nil
		},
	)

	if err == nil {
		t.Error("Seharusnya error karena secret key salah")
	}
}

// TC-JWT-05
// Branch: token string rusak/invalid harus gagal diparse
func TestParseToken_InvalidTokenString(t *testing.T) {

	invalidToken := "ini.bukan.token.valid"

	claims := &JWTClaims{}

	_, err := jwt.ParseWithClaims(
		invalidToken,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return SecretKey, nil
		},
	)

	if err == nil {
		t.Error("Seharusnya error karena token tidak valid")
	}
}
