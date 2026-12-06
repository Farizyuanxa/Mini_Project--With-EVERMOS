package utils

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalFileStorage_SaveProductPhotoAndRemove(t *testing.T) {
	dir := t.TempDir()
	storage := NewLocalFileStorage(dir)

	t.Run("accepts valid image extensions and generates unique filenames", func(t *testing.T) {
		exts := []string{".jpg", ".jpeg", ".png", ".webp", ".PNG"}
		seen := make(map[string]bool)

		for _, ext := range exts {
			payload := []byte("fake-image-bytes-" + ext)
			urlPath, err := storage.SaveProductPhoto(UploadedFile{
				Filename: "photo" + ext,
				Size:     int64(len(payload)),
				Content:  bytes.NewReader(payload),
			})
			if err != nil {
				t.Fatalf("SaveProductPhoto(%s) failed: %v", ext, err)
			}
			if !strings.HasPrefix(urlPath, "/uploads/produk_") {
				t.Fatalf("unexpected urlPath: %q", urlPath)
			}
			if seen[urlPath] {
				t.Fatalf("expected unique filename, got duplicate %q", urlPath)
			}
			seen[urlPath] = true

			diskPath := filepath.Join(dir, filepath.Base(urlPath))
			saved, err := os.ReadFile(diskPath)
			if err != nil {
				t.Fatalf("read saved file: %v", err)
			}
			if !bytes.Equal(saved, payload) {
				t.Fatalf("saved bytes mismatch")
			}

			if err := storage.Remove(urlPath); err != nil {
				t.Fatalf("Remove failed: %v", err)
			}
			if _, err := os.Stat(diskPath); !os.IsNotExist(err) {
				t.Fatalf("expected file to be removed, stat err=%v", err)
			}
		}
	})

	t.Run("rejects disallowed extension", func(t *testing.T) {
		_, err := storage.SaveProductPhoto(UploadedFile{
			Filename: "script.exe",
			Size:     4,
			Content:  bytes.NewReader([]byte("test")),
		})
		if !errors.Is(err, ErrInvalidFileExtension) {
			t.Fatalf("expected ErrInvalidFileExtension, got %v", err)
		}
	})

	t.Run("rejects files larger than 2MB", func(t *testing.T) {
		oversized := make([]byte, MaxUploadFileSize+1)
		_, err := storage.SaveProductPhoto(UploadedFile{
			Filename: "big.jpg",
			Size:     int64(len(oversized)),
			Content:  bytes.NewReader(oversized),
		})
		if !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("expected ErrFileTooLarge, got %v", err)
		}

		// Also verify LimitReader catches undeclared Size > 2MB
		_, err = storage.SaveProductPhoto(UploadedFile{
			Filename: "big-stream.png",
			Size:     0,
			Content:  bytes.NewReader(oversized),
		})
		if !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("expected ErrFileTooLarge from stream limit, got %v", err)
		}
	})

	t.Run("rejects empty file", func(t *testing.T) {
		_, err := storage.SaveProductPhoto(UploadedFile{
			Filename: "empty.webp",
			Size:     0,
			Content:  bytes.NewReader(nil),
		})
		if !errors.Is(err, ErrEmptyFile) {
			t.Fatalf("expected ErrEmptyFile, got %v", err)
		}
	})
}
