package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"evermos-api/pkg/utils"
)

type contextKey string

const (
	contextKeyUserID  contextKey = "user_id"
	contextKeyIsAdmin contextKey = "is_admin"
	contextKeyTokoID  contextKey = "toko_id"
)

// TokenClaims holds authenticated user claims extracted from a JWT or bearer token.
type TokenClaims struct {
	UserID  int
	IsAdmin bool
	TokoID  int
}

// TokenValidator verifies bearer tokens and returns parsed claims.
type TokenValidator interface {
	Validate(token string) (*TokenClaims, error)
}

type jwtValidatorAdapter struct {
	manager *utils.JWTManager
}

func (a jwtValidatorAdapter) Validate(token string) (*TokenClaims, error) {
	claims, err := a.manager.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	return &TokenClaims{
		UserID:  claims.UserID,
		IsAdmin: claims.IsAdmin,
		TokoID:  claims.TokoID,
	}, nil
}

// GetUserID retrieves the authenticated user ID from context.
func GetUserID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(contextKeyUserID).(int)
	return id, ok
}

// GetIsAdmin retrieves the admin role flag from context.
func GetIsAdmin(ctx context.Context) bool {
	isAdmin, ok := ctx.Value(contextKeyIsAdmin).(bool)
	return ok && isAdmin
}

// GetTokoID retrieves the authenticated user's store ID from context.
func GetTokoID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(contextKeyTokoID).(int)
	return id, ok
}

// ExtractBearerToken parses and validates the "Authorization: Bearer <token>" header.
func ExtractBearerToken(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("missing authorization header")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New("invalid authorization header format")
	}

	return strings.TrimSpace(parts[1]), nil
}

// JWTMiddleware validates Bearer JWT tokens using utils.JWTManager and injects claims into context.
func JWTMiddleware(jwtManager *utils.JWTManager) func(http.Handler) http.Handler {
	if jwtManager == nil {
		return AuthMiddleware(nil)
	}
	return AuthMiddleware(jwtValidatorAdapter{manager: jwtManager})
}

// AuthMiddleware validates the Authorization Bearer token and injects claims into context.
func AuthMiddleware(validator TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if validator == nil {
				utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "token validator is not configured")
				return
			}

			token, err := ExtractBearerToken(r)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "unauthorized", err.Error())
				return
			}

			claims, err := validator.Validate(token)
			if err != nil || claims == nil {
				utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), contextKeyUserID, claims.UserID)
			ctx = context.WithValue(ctx, contextKeyIsAdmin, claims.IsAdmin)
			ctx = context.WithValue(ctx, contextKeyTokoID, claims.TokoID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AdminOnlyMiddleware restricts access to authenticated users with is_admin=true.
func AdminOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !GetIsAdmin(r.Context()) {
			utils.WriteError(w, http.StatusForbidden, "forbidden", "admin access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RecoveryMiddleware recovers from panics in HTTP handlers and returns a JSON 500 error.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				utils.WriteError(w, http.StatusInternalServerError, "internal server error", "unexpected server panic")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
