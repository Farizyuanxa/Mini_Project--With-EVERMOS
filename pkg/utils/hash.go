package utils

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	pbkdf2SaltBytes  = 16
	pbkdf2Iterations = 100000
	pbkdf2KeyLength  = 32
	pbkdf2Scheme     = "pbkdf2_sha256"
)

// HashPassword hashes a plaintext password using PBKDF2-HMAC-SHA256 with a random salt.
// This uses only the Go standard library and can be swapped for bcrypt when external
// dependencies are added.
func HashPassword(password string) (string, error) {
	salt := make([]byte, pbkdf2SaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	derived, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, pbkdf2KeyLength)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}

	return fmt.Sprintf("%s$%s$%s", pbkdf2Scheme, hex.EncodeToString(salt), hex.EncodeToString(derived)), nil
}

// VerifyPassword checks whether a plaintext password matches an encoded password hash.
func VerifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 3 || parts[0] != pbkdf2Scheme {
		return false
	}

	salt, err := hex.DecodeString(parts[1])
	if err != nil || len(salt) == 0 {
		return false
	}

	expected, err := hex.DecodeString(parts[2])
	if err != nil || len(expected) == 0 {
		return false
	}

	derived, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, len(expected))
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(derived, expected) == 1
}
