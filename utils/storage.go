package utils

import (
	"os"
	"path/filepath"
)

// StoragePath mengembalikan path file/folder relatif terhadap STORAGE_PATH
// jika environment variable tersebut diatur (misalnya "/data" pada Railway Volume),
// atau relatif terhadap direktori kerja saat dijalankan secara lokal.
func StoragePath(parts ...string) string {
	base := os.Getenv("STORAGE_PATH")
	rel := filepath.Join(parts...)
	if base == "" {
		return rel
	}
	return filepath.Join(base, rel)
}
