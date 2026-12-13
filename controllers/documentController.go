package controllers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"e-arsip-rsa/config"
	"e-arsip-rsa/models"
	"e-arsip-rsa/utils"

	"github.com/gin-gonic/gin"
)

// ======================================================
// RESPONSE DOKUMEN
// ======================================================

type DocumentResponse struct {
	IDDokumen       uint   `json:"id_dokumen"`
	IDUser          uint   `json:"id_user"`
	NamaDokumen     string `json:"nama_dokumen"`
	Kategori        string `json:"kategori"`
	UkuranFile      int64  `json:"ukuran_file"`
	TipeFile        string `json:"tipe_file"`
	EncryptedFile   string `json:"encrypted_file"`
	EncryptedAESKey string `json:"encrypted_aes_key"`
	PublicKeyUsed   string `json:"public_key_used"`
	Status          string `json:"status"`
	CreatedAt       string `json:"created_at"`
}

// ======================================================
// GET ALL DOCUMENTS
// ======================================================

func GetDocuments(c *gin.Context) {

	var dokumenList []models.Dokumen

	query := config.DB.Order("created_at DESC")
	if kategoriFilter := strings.TrimSpace(c.Query("kategori")); kategoriFilter != "" && strings.ToLower(kategoriFilter) != "semua" {
		query = query.Where("kategori = ?", kategoriFilter)
	}

	err := query.Find(&dokumenList).Error

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data dokumen",
		})

		return
	}

	result := make([]DocumentResponse, 0)

	for _, d := range dokumenList {
		kategori := strings.TrimSpace(d.Kategori)
		if kategori == "" {
			kategori = "Lainnya"
		}

		result = append(result, DocumentResponse{
			IDDokumen:       d.IDDokumen,
			IDUser:          d.IDUser,
			NamaDokumen:     d.NamaDokumen,
			Kategori:        kategori,
			UkuranFile:      d.UkuranFile,
			TipeFile:        d.TipeFile,
			EncryptedFile:   d.EncryptedFile,
			EncryptedAESKey: d.EncryptedAESKey,
			PublicKeyUsed:   d.PublicKeyUsed,
			Status:          d.Status,
			CreatedAt:       d.CreatedAt.Format("2006-01-02T15:04:05"),
		})
	}

	c.JSON(http.StatusOK, result)
}

// ======================================================
// GET DOCUMENT BY ID
// ======================================================

func GetDocumentByID(c *gin.Context) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID dokumen tidak valid",
		})

		return
	}

	var dokumen models.Dokumen

	err = config.DB.
		First(&dokumen, uint(id)).
		Error

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Dokumen tidak ditemukan",
		})

		return
	}

	c.JSON(http.StatusOK, dokumen)
}

// encryptAndSaveFile mengenkripsi byte file dengan AES-256, mengamankan
// kunci AES dengan RSA Public Key, lalu menyimpannya sebagai file .enc.
func encryptAndSaveFile(fileData []byte, filename string) (string, string, string, string, error) {
	encryptedDir := utils.StoragePath("uploads", "encrypted")
	os.MkdirAll(encryptedDir, 0755)

	aesKey := make([]byte, 32)
	if _, err := rand.Read(aesKey); err != nil {
		return "", "", "", "Gagal membuat AES Key", err
	}

	encryptedFile, err := utils.EncryptAES(fileData, aesKey)
	if err != nil {
		return "", "", "", "Gagal melakukan enkripsi AES", err
	}

	publicKey, err := utils.LoadPublicKey()
	if err != nil {
		return "", "", "", "Public key RSA tidak ditemukan", err
	}

	encryptedAESKey, err := utils.EncryptRSA(aesKey, publicKey)
	if err != nil {
		return "", "", "", "Gagal mengenkripsi AES Key dengan RSA", err
	}

	encryptedAESKeyBase64 := base64.StdEncoding.EncodeToString(encryptedAESKey)

	publicKeyData, err := os.ReadFile(utils.StoragePath("keys", "public.pem"))
	if err != nil {
		return "", "", "", "Public key tidak ditemukan", err
	}

	encryptedPath := filepath.Join(encryptedDir, filename+".enc")
	if err := os.WriteFile(encryptedPath, encryptedFile, 0644); err != nil {
		return "", "", "", "Gagal menyimpan file terenkripsi", err
	}

	return encryptedPath, encryptedAESKeyBase64, string(publicKeyData), "", nil
}

// ======================================================
// UPLOAD DOCUMENT
// Setelah upload, dokumen langsung dienkripsi otomatis
// menggunakan AES-256 dan kunci AES diamankan dengan RSA.
// ======================================================

func UploadDocument(c *gin.Context) {

	file, err := c.FormFile("file")

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "File wajib dipilih",
		})

		return
	}

	// Pastikan folder tersedia
	originalDir := utils.StoragePath("uploads", "original")
	os.MkdirAll(originalDir, 0755)

	filename := filepath.Base(file.Filename)

	savePath := filepath.Join(
		originalDir,
		filename,
	)

	err = c.SaveUploadedFile(file, savePath)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menyimpan file",
			"error":   err.Error(),
		})

		return
	}

	userID := c.GetUint("userID")

	// Baca file asli lalu hapus dari folder original
	fileData, err := os.ReadFile(savePath)
	os.Remove(savePath)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal membaca file untuk enkripsi",
			"error":   err.Error(),
		})

		return
	}

	encryptedPath, encryptedAESKeyBase64, publicKeyUsed, errMsg, err := encryptAndSaveFile(fileData, filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": errMsg,
			"error":   err.Error(),
		})
		return
	}

	kategori := strings.TrimSpace(c.PostForm("kategori"))
	if kategori == "" {
		kategori = "Lainnya"
	}

	// Simpan ke database (satu tabel dokumen)
	dokumen := models.Dokumen{
		IDUser:          userID,
		NamaDokumen:     filename,
		Kategori:        kategori,
		UkuranFile:      file.Size,
		TipeFile:        filepath.Ext(filename),
		EncryptedFile:   encryptedPath,
		EncryptedAESKey: encryptedAESKeyBase64,
		PublicKeyUsed:   publicKeyUsed,
		Status:          "terenkripsi",
	}

	err = config.DB.Create(&dokumen).Error

	if err != nil {

		os.Remove(encryptedPath)

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menyimpan data dokumen",
			"error":   err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Upload berhasil, dokumen otomatis terenkripsi",
		"data":    dokumen,
	})
}

// ======================================================
// RE-ENCRYPT DOCUMENT (SETELAH DIDEKRIPSI)
// ADMINISTRATOR ONLY
// ======================================================

func EncryptDocument(c *gin.Context) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID dokumen tidak valid",
		})

		return
	}

	var dokumen models.Dokumen

	err = config.DB.
		First(&dokumen, uint(id)).
		Error

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Dokumen tidak ditemukan",
		})

		return
	}

	if strings.ToLower(dokumen.Status) == "terenkripsi" {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Dokumen sudah dalam status terenkripsi",
		})

		return
	}

	decryptedPath := filepath.Join(
		utils.StoragePath("uploads", "original"),
		"decrypted_"+filepath.Base(dokumen.NamaDokumen),
	)

	fileData, readErr := os.ReadFile(decryptedPath)
	if readErr == nil {
		encryptedPath, encryptedAESKeyBase64, publicKeyUsed, errMsg, encErr := encryptAndSaveFile(
			fileData,
			filepath.Base(dokumen.NamaDokumen),
		)
		if encErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": errMsg,
				"error":   encErr.Error(),
			})
			return
		}

		// Hapus file hasil dekripsi setelah berhasil dienkripsi ulang
		os.Remove(decryptedPath)

		dokumen.EncryptedFile = encryptedPath
		dokumen.EncryptedAESKey = encryptedAESKeyBase64
		dokumen.PublicKeyUsed = publicKeyUsed
	} else {
		// Jika file decrypted_ tidak ada (misal container restart), pastikan file .enc masih ada
		if dokumen.EncryptedFile == "" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "File dokumen tidak ditemukan di server",
			})
			return
		}
		if _, statErr := os.Stat(dokumen.EncryptedFile); statErr != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "File dokumen tidak ditemukan di server",
			})
			return
		}
	}

	dokumen.Status = "terenkripsi"
	if err := config.DB.Save(&dokumen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal memperbarui status dokumen",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Dokumen berhasil dienkripsi kembali",
		"data":    dokumen,
	})
}

// ======================================================
// DECRYPT DOCUMENT
// RSA = Decrypt AES Key
// AES = Decrypt File
// ======================================================

func DecryptDocument(c *gin.Context) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID dokumen tidak valid",
		})

		return
	}

	var dokumen models.Dokumen

	err = config.DB.
		First(&dokumen, uint(id)).
		Error

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Dokumen tidak ditemukan",
		})

		return
	}

	if dokumen.Status != "terenkripsi" {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Dokumen belum terenkripsi atau sudah didekripsi",
		})

		return
	}

	// ==================================================
	// BACA FILE TERENKRIPSI
	// ==================================================

	encryptedFileData, err := os.ReadFile(dokumen.EncryptedFile)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "File terenkripsi tidak ditemukan",
			"error":   err.Error(),
		})

		return
	}

	// ==================================================
	// DECODE AES KEY DARI BASE64
	// ==================================================

	encryptedAESKey, err :=
		base64.StdEncoding.DecodeString(dokumen.EncryptedAESKey)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Encrypted AES Key tidak valid",
		})

		return
	}

	// ==================================================
	// LOAD PRIVATE KEY
	// ==================================================

	privateKey, err := utils.LoadPrivateKey()

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Private key RSA tidak ditemukan",
			"error":   err.Error(),
		})

		return
	}

	// ==================================================
	// RSA DECRYPT AES KEY
	// ==================================================

	aesKey, err := utils.DecryptRSA(encryptedAESKey, privateKey)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal membuka AES Key dengan RSA",
			"error":   err.Error(),
		})

		return
	}

	// ==================================================
	// AES DECRYPT FILE
	// ==================================================

	decryptedFile, err := utils.DecryptAES(encryptedFileData, aesKey)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal melakukan dekripsi AES",
			"error":   err.Error(),
		})

		return
	}

	// ==================================================
	// SIMPAN HASIL DEKRIPSI
	// ==================================================

	originalDir := utils.StoragePath("uploads", "original")
	os.MkdirAll(originalDir, 0755)

	decryptedName := "decrypted_" + filepath.Base(dokumen.NamaDokumen)
	decryptedPath := filepath.Join(originalDir, decryptedName)

	err = os.WriteFile(decryptedPath, decryptedFile, 0644)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menyimpan hasil dekripsi",
			"error":   err.Error(),
		})

		return
	}

	// ==================================================
	// UPDATE STATUS
	// ==================================================

	dokumen.Status = "terdekripsi"

	config.DB.Save(&dokumen)

	c.JSON(http.StatusOK, gin.H{
		"message": "Dokumen berhasil didekripsi",
		"file":    decryptedPath,
	})
}

// ======================================================
// DOWNLOAD DOCUMENT
// ======================================================

func DownloadDocument(c *gin.Context) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID dokumen tidak valid",
		})

		return
	}

	var dokumen models.Dokumen

	err = config.DB.
		First(&dokumen, uint(id)).
		Error

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Dokumen tidak ditemukan",
		})

		return
	}

	isAdmin := utils.IsAdminRole(c.GetString("role"))
	downloadType := strings.ToLower(strings.TrimSpace(c.Query("type")))

	serveEncrypted := func() {
		if dokumen.EncryptedFile == "" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "File terenkripsi tidak ditemukan",
			})
			return
		}
		if _, err := os.Stat(dokumen.EncryptedFile); err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "File terenkripsi tidak ditemukan di server",
			})
			return
		}
		c.FileAttachment(
			dokumen.EncryptedFile,
			filepath.Base(dokumen.EncryptedFile),
		)
	}

	// Admin dapat mengunduh file terenkripsi (.enc) langsung tanpa dekripsi terlebih dahulu
	if downloadType == "encrypted" {
		if !isAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Hanya Administrator yang dapat mengunduh file terenkripsi",
			})
			return
		}
		serveEncrypted()
		return
	}

	filePath := filepath.Join(
		utils.StoragePath("uploads", "original"),
		"decrypted_"+dokumen.NamaDokumen,
	)

	if _, err := os.Stat(filePath); err != nil {
		// Jika belum didekripsi: Admin tetap bisa langsung mengunduh file .enc
		if isAdmin {
			serveEncrypted()
			return
		}

		c.JSON(http.StatusForbidden, gin.H{
			"message": "Dokumen belum didekripsi oleh Administrator",
		})

		return
	}

	c.FileAttachment(
		filePath,
		"decrypted_"+dokumen.NamaDokumen,
	)
}

// ======================================================
// DELETE DOCUMENT
// ADMINISTRATOR ONLY
// ======================================================

func DeleteDocument(c *gin.Context) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID dokumen tidak valid",
		})

		return
	}

	var dokumen models.Dokumen

	err = config.DB.
		First(&dokumen, uint(id)).
		Error

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Dokumen tidak ditemukan",
		})

		return
	}

	// Hapus file terenkripsi
	if dokumen.EncryptedFile != "" {
		os.Remove(dokumen.EncryptedFile)
	}

	// Hapus hasil dekripsi jika ada
	decryptedPath := filepath.Join(
		utils.StoragePath("uploads", "original"),
		"decrypted_"+dokumen.NamaDokumen,
	)

	os.Remove(decryptedPath)

	// Hapus data dari database
	config.DB.Delete(&dokumen)

	c.JSON(http.StatusOK, gin.H{
		"message": "Dokumen berhasil dihapus",
	})
}
