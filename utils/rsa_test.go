package utils

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"testing"
)

// ======================================================
// WHITE-BOX TEST — EncryptRSA & DecryptRSA
// utils/rsa.go
// ======================================================

// helper: generate RSA key pair untuk testing
func generateTestKeyPair(t *testing.T) (*rsa.PrivateKey, *rsa.PublicKey) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Gagal generate RSA key: %v", err)
	}
	return privateKey, &privateKey.PublicKey
}

// TC-RSA-01
// Path normal: enkripsi RSA lalu dekripsi harus menghasilkan data asli
func TestEncryptDecryptRSA_Normal(t *testing.T) {

	privateKey, publicKey := generateTestKeyPair(t)

	aesKey := make([]byte, 32) // simulasi AES key

	encrypted, err := EncryptRSA(aesKey, publicKey)

	if err != nil {
		t.Fatalf("EncryptRSA gagal: %v", err)
	}

	decrypted, err := DecryptRSA(encrypted, privateKey)

	if err != nil {
		t.Fatalf("DecryptRSA gagal: %v", err)
	}

	if !bytes.Equal(decrypted, aesKey) {
		t.Error("Hasil dekripsi RSA tidak sama dengan data asli")
	}
}

// TC-RSA-02
// Branch: dekripsi dengan private key yang salah harus error
func TestDecryptRSA_WrongPrivateKey(t *testing.T) {

	_, publicKey := generateTestKeyPair(t)
	wrongPrivateKey, _ := generateTestKeyPair(t) // key berbeda

	aesKey := make([]byte, 32)

	encrypted, err := EncryptRSA(aesKey, publicKey)

	if err != nil {
		t.Fatalf("EncryptRSA gagal: %v", err)
	}

	_, err = DecryptRSA(encrypted, wrongPrivateKey)

	if err == nil {
		t.Error("Seharusnya error karena private key tidak cocok dengan public key yang digunakan enkripsi")
	}
}

// TC-RSA-03
// Branch: data kosong dienkripsi RSA harus berhasil (RSA bisa enkripsi data kosong)
func TestEncryptRSA_EmptyData(t *testing.T) {

	_, publicKey := generateTestKeyPair(t)

	_, err := EncryptRSA([]byte{}, publicKey)

	if err != nil {
		t.Errorf("EncryptRSA data kosong seharusnya berhasil, tapi error: %v", err)
	}
}

// TC-RSA-04
// Branch: data melebihi batas RSA PKCS1v15 (> modulus - 11 byte) harus error
func TestEncryptRSA_DataTooLarge(t *testing.T) {

	_, publicKey := generateTestKeyPair(t)

	// 2048-bit key = 256 byte modulus, max data = 256 - 11 = 245 byte
	// Buat data 300 byte agar pasti melebihi batas
	largeData := make([]byte, 300)

	_, err := EncryptRSA(largeData, publicKey)

	if err == nil {
		t.Error("Seharusnya error karena data melebihi batas maksimum RSA PKCS1v15")
	}
}

// TC-RSA-05
// Statement: GenerateRSAKey harus menghasilkan key valid 2048-bit
func TestGenerateRSAKey(t *testing.T) {

	privateKey, err := GenerateRSAKey()

	if err != nil {
		t.Fatalf("GenerateRSAKey gagal: %v", err)
	}

	if privateKey == nil {
		t.Fatal("Private key nil")
	}

	if privateKey.N.BitLen() != 2048 {
		t.Errorf("Ukuran key seharusnya 2048 bit, tapi: %d", privateKey.N.BitLen())
	}
}

// TC-RSA-06
// Statement: dua enkripsi data yang sama harus menghasilkan ciphertext berbeda (PKCS1v15 pakai random padding)
func TestEncryptRSA_RandomPadding(t *testing.T) {

	_, publicKey := generateTestKeyPair(t)
	data := make([]byte, 32)

	cipher1, err1 := EncryptRSA(data, publicKey)
	cipher2, err2 := EncryptRSA(data, publicKey)

	if err1 != nil || err2 != nil {
		t.Fatalf("EncryptRSA gagal: %v %v", err1, err2)
	}

	if bytes.Equal(cipher1, cipher2) {
		t.Error("RSA PKCS1v15 seharusnya menghasilkan ciphertext berbeda tiap enkripsi (random padding)")
	}
}
