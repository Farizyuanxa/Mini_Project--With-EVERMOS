package utils

import (
	"errors"
	"testing"
	"time"
)

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	mgr := NewJWTManager("super-secret-key", time.Hour)

	token, err := mgr.GenerateToken(42, true, 7)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := mgr.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}

	if claims.UserID != 42 {
		t.Fatalf("expected user_id=42, got %d", claims.UserID)
	}
	if !claims.IsAdmin {
		t.Fatal("expected is_admin=true, got false")
	}
	if claims.TokoID != 7 {
		t.Fatalf("expected toko_id=7, got %d", claims.TokoID)
	}
}

func TestJWTManager_RejectsInvalidTokens(t *testing.T) {
	mgr := NewJWTManager("super-secret-key", time.Hour)
	otherMgr := NewJWTManager("different-secret", time.Hour)

	tokenFromOtherSecret, err := otherMgr.GenerateToken(1, false, 2)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if _, err := mgr.ValidateToken(tokenFromOtherSecret); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for wrong secret, got %v", err)
	}

	if _, err := mgr.ValidateToken("not-a-jwt"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for malformed token, got %v", err)
	}

	expiredMgr := &JWTManager{
		secret: []byte("super-secret-key"),
		issuer: "evermos-api",
		ttl:    -time.Minute,
	}
	expiredToken, err := expiredMgr.GenerateToken(1, false, 2)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if _, err := mgr.ValidateToken(expiredToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for expired token, got %v", err)
	}
}

func TestJWTManager_EmptySecret(t *testing.T) {
	mgr := NewJWTManager("", time.Hour)
	if _, err := mgr.GenerateToken(1, false, 1); !errors.Is(err, ErrEmptySecret) {
		t.Fatalf("expected ErrEmptySecret, got %v", err)
	}
}
