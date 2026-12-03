package utils

import (
	"bytes"
	"crypto/aes"
	"testing"
)

// ======================================================
// WHITE-BOX TEST — EncryptAES & DecryptAES
// utils/aes.go
// ======================================================

// TC-AES-01
// Path normal: enkripsi lalu dekripsi harus menghasilkan data asli
func TestEncryptDecryptAES_Normal(t *testing.T) {

	key := make([]byte, 32) // AES-256
	plainData := []byte("Ini adalah dokumen rahasia.")

	cipherText, err := EncryptAES(plainData, key)

	if err != nil {
		t.Fatalf("EncryptAES gagal: %v", err)
	}

	result, err := DecryptAES(cipherText, key)

	if err != nil {
		t.Fatalf("DecryptAES gagal: %v", err)
	}

	if !bytes.Equal(result, plainData) {
		t.Errorf("Hasil dekripsi tidak sama.\nExpected: %s\nGot:      %s", plainData, result)
	}
}

// TC-AES-02
// Branch: key dengan ukuran tidak valid (bukan 16/24/32 byte) harus error
func TestEncryptAES_InvalidKeySize(t *testing.T) {

	invalidKey := []byte("terlalupendek") // 13 byte — tidak valid
	plainData := []byte("data")

	_, err := EncryptAES(plainData, invalidKey)

	if err == nil {
		t.Error("Seharusnya error karena ukuran key tidak valid, tapi tidak ada error")
	}
}

// TC-AES-03
// Branch: dekripsi dengan key yang salah harus menghasilkan data yang berbeda (atau error)
func TestDecryptAES_WrongKey(t *testing.T) {

	correctKey := make([]byte, 32)
	wrongKey := make([]byte, 32)
	wrongKey[0] = 0xFF // Beda dari correctKey

	plainData := []byte("dokumen penting")

	cipherText, err := EncryptAES(plainData, correctKey)

	if err != nil {
		t.Fatalf("EncryptAES gagal: %v", err)
	}

	result, err := DecryptAES(cipherText, wrongKey)

	// Dengan CFB mode, DecryptAES tidak selalu error —
	// tapi hasilnya HARUS berbeda dari data asli
	if err == nil && bytes.Equal(result, plainData) {
		t.Error("Dekripsi dengan key salah seharusnya tidak menghasilkan data asli")
	}
}

// TC-AES-04
// Branch: enkripsi data kosong (0 byte) harus tetap berhasil
func TestEncryptAES_EmptyData(t *testing.T) {

	key := make([]byte, 32)
	plainData := []byte{} // kosong

	cipherText, err := EncryptAES(plainData, key)

	if err != nil {
		t.Fatalf("EncryptAES dengan data kosong gagal: %v", err)
	}

	// Panjang output minimal harus = BlockSize (IV)
	if len(cipherText) < aes.BlockSize {
		t.Errorf("CipherText terlalu pendek: %d byte", len(cipherText))
	}
}

// TC-AES-05
// Statement: IV acak — dua enkripsi data sama HARUS menghasilkan ciphertext berbeda
func TestEncryptAES_RandomIV(t *testing.T) {

	key := make([]byte, 32)
	plainData := []byte("data yang sama")

	cipher1, err1 := EncryptAES(plainData, key)
	cipher2, err2 := EncryptAES(plainData, key)

	if err1 != nil || err2 != nil {
		t.Fatalf("EncryptAES gagal: %v %v", err1, err2)
	}

	if bytes.Equal(cipher1, cipher2) {
		t.Error("IV seharusnya acak — dua enkripsi data sama tidak boleh menghasilkan ciphertext identik")
	}
}

// TC-AES-06
// Branch: dekripsi dengan key ukuran tidak valid harus error
func TestDecryptAES_InvalidKeySize(t *testing.T) {

	invalidKey := []byte("pendek") // 6 byte
	fakeCipher := make([]byte, aes.BlockSize+10)

	_, err := DecryptAES(fakeCipher, invalidKey)

	if err == nil {
		t.Error("Seharusnya error karena key tidak valid")
	}
}

// TC-AES-07
// Key AES-128 (16 byte) juga harus bisa enkripsi & dekripsi
func TestEncryptDecryptAES_Key128(t *testing.T) {

	key := make([]byte, 16) // AES-128
	plainData := []byte("tes dengan 128-bit key")

	cipher, err := EncryptAES(plainData, key)

	if err != nil {
		t.Fatalf("EncryptAES 128-bit gagal: %v", err)
	}

	result, err := DecryptAES(cipher, key)

	if err != nil {
		t.Fatalf("DecryptAES 128-bit gagal: %v", err)
	}

	if !bytes.Equal(result, plainData) {
		t.Error("Hasil dekripsi 128-bit tidak sesuai data asli")
	}
}
