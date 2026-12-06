package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrInvalidToken indicates that a JWT token is malformed, expired, or has an invalid signature.
	ErrInvalidToken = errors.New("invalid or expired token")
	// ErrEmptySecret indicates that the JWT signing secret was not configured.
	ErrEmptySecret = errors.New("jwt secret cannot be empty")
)

// JWTClaims defines the custom JWT payload claims used by Evermos API.
type JWTClaims struct {
	UserID  int  `json:"user_id"`
	IsAdmin bool `json:"is_admin"`
	TokoID  int  `json:"toko_id"`
	jwt.RegisteredClaims
}

// JWTManager handles HS256 JWT token generation and validation.
type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// NewJWTManager constructs a JWTManager with the given secret and token lifetime.
// If ttl <= 0, it defaults to 24 hours.
func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &JWTManager{
		secret: []byte(secret),
		issuer: "evermos-api",
		ttl:    ttl,
	}
}

// GenerateToken creates a signed HS256 JWT containing user_id, is_admin, and toko_id claims.
func (m *JWTManager) GenerateToken(userID int, isAdmin bool, tokoID int) (string, error) {
	if len(m.secret) == 0 {
		return "", ErrEmptySecret
	}

	now := time.Now().UTC()
	claims := JWTClaims{
		UserID:  userID,
		IsAdmin: isAdmin,
		TokoID:  tokoID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

// ValidateToken verifies an HS256 JWT string and returns its parsed claims.
func (m *JWTManager) ValidateToken(tokenString string) (*JWTClaims, error) {
	if len(m.secret) == 0 {
		return nil, ErrEmptySecret
	}

	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
