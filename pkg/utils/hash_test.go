package utils

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	password := "RahasiaEvermos123!"

	hashed, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if !strings.HasPrefix(hashed, "pbkdf2_sha256$") {
		t.Fatalf("unexpected hash format: %s", hashed)
	}

	if !VerifyPassword(password, hashed) {
		t.Fatal("VerifyPassword returned false for valid password")
	}

	if VerifyPassword("wrong-password", hashed) {
		t.Fatal("VerifyPassword returned true for wrong password")
	}

	if VerifyPassword(password, "malformed-hash") {
		t.Fatal("VerifyPassword returned true for malformed hash")
	}
}
