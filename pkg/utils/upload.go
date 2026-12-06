package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DefaultUploadDir is the default local directory for uploaded product photos.
	DefaultUploadDir = "./uploads"
	// MaxUploadFileSize limits each uploaded photo file to 2MB.
	MaxUploadFileSize int64 = 2 << 20
)

var (
	// ErrInvalidFileExtension indicates an uploaded file has an unsupported image extension.
	ErrInvalidFileExtension = errors.New("file extension must be .jpg, .jpeg, .png, or .webp")
	// ErrFileTooLarge indicates an uploaded file exceeds the 2MB per-file size limit.
	ErrFileTooLarge = errors.New("file size exceeds maximum limit of 2MB")
	// ErrEmptyFile indicates an uploaded file contains zero bytes.
	ErrEmptyFile = errors.New("uploaded file cannot be empty")
)

// UploadedFile represents a validated or incoming multipart file stream.
type UploadedFile struct {
	Filename string
	Size     int64
	Content  io.Reader
}

// FileStorage defines persistence for uploaded product image files.
type FileStorage interface {
	SaveProductPhoto(file UploadedFile) (string, error)
	Remove(urlPath string) error
}

// LocalFileStorage stores uploaded product photos on the local filesystem.
type LocalFileStorage struct {
	dir string
}

// NewLocalFileStorage constructs a LocalFileStorage using dir, or DefaultUploadDir when empty.
func NewLocalFileStorage(dir string) *LocalFileStorage {
	cleanDir := strings.TrimSpace(dir)
	if cleanDir == "" {
		cleanDir = DefaultUploadDir
	}
	return &LocalFileStorage{dir: cleanDir}
}

// SaveProductPhoto validates the extension and 2MB size limit, saves the file with a unique
// filename inside the configured upload directory, and returns the stored URL path.
func (s *LocalFileStorage) SaveProductPhoto(file UploadedFile) (string, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(file.Filename)))
	if !isAllowedImageExt(ext) {
		return "", ErrInvalidFileExtension
	}
	if file.Size > MaxUploadFileSize {
		return "", ErrFileTooLarge
	}
	if file.Content == nil {
		return "", ErrEmptyFile
	}

	data, err := io.ReadAll(io.LimitReader(file.Content, MaxUploadFileSize+1))
	if err != nil {
		return "", fmt.Errorf("read uploaded file: %w", err)
	}
	if len(data) == 0 {
		return "", ErrEmptyFile
	}
	if int64(len(data)) > MaxUploadFileSize {
		return "", ErrFileTooLarge
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", fmt.Errorf("create upload directory: %w", err)
	}

	uniqueName, err := generateUniquePhotoName(ext)
	if err != nil {
		return "", err
	}

	targetPath := filepath.Join(s.dir, uniqueName)
	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return "", fmt.Errorf("write uploaded file: %w", err)
	}

	return "/uploads/" + uniqueName, nil
}

// Remove deletes a previously stored photo file, ignoring missing-file errors.
func (s *LocalFileStorage) Remove(urlPath string) error {
	base := filepath.Base(strings.TrimSpace(urlPath))
	if base == "" || base == "." || base == "/" {
		return nil
	}
	if err := os.Remove(filepath.Join(s.dir, base)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove uploaded file: %w", err)
	}
	return nil
}

func isAllowedImageExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

func generateUniquePhotoName(ext string) (string, error) {
	var randBytes [8]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return "", fmt.Errorf("generate unique filename: %w", err)
	}
	return fmt.Sprintf("produk_%d_%s%s", time.Now().UTC().UnixNano(), hex.EncodeToString(randBytes[:]), ext), nil
}
