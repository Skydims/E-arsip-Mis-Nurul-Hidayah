package utils

import (
	"path/filepath"
	"testing"
)

func TestStoragePath_Default(t *testing.T) {
	t.Setenv("STORAGE_PATH", "")
	got := StoragePath("uploads", "encrypted")
	want := filepath.Join("uploads", "encrypted")
	if got != want {
		t.Errorf("Expected %q, got %q", want, got)
	}
}

func TestStoragePath_WithEnv(t *testing.T) {
	t.Setenv("STORAGE_PATH", "/data")
	got := StoragePath("keys", "public.pem")
	want := filepath.Join("/data", "keys", "public.pem")
	if got != want {
		t.Errorf("Expected %q, got %q", want, got)
	}
}
