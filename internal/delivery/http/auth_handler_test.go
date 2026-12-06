package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/usecase"
)

type mockAuthUsecase struct {
	registerFn func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error)
	loginFn    func(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error)
}

func (m *mockAuthUsecase) Register(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
	if m.registerFn != nil {
		return m.registerFn(ctx, req)
	}
	return nil, nil
}

func (m *mockAuthUsecase) Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, req)
	}
	return nil, nil
}

func TestAuthHandler_Register(t *testing.T) {
	t.Run("201 Created and does not expose kata_sandi", func(t *testing.T) {
		uc := &mockAuthUsecase{
			registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
				return &models.RegisterResponse{
					User: models.User{
						ID:        1,
						Nama:      req.Nama,
						Email:     req.Email,
						NoTelp:    req.NoTelp,
						KataSandi: "secret-hash-must-not-appear",
					},
					Toko: models.Toko{
						ID:       10,
						UserID:   1,
						NamaToko: "Toko " + req.Nama,
					},
				}, nil
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		body := `{"nama":"Andi","email":"andi@example.com","no_telp":"081234567890","kata_sandi":"secret123"}`
		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d", rec.Code)
		}

		raw := rec.Body.String()
		if strings.Contains(raw, "secret-hash-must-not-appear") || strings.Contains(raw, "kata_sandi") {
			t.Fatalf("response must not expose kata_sandi: %s", raw)
		}
	})

	t.Run("409 Conflict on duplicate email", func(t *testing.T) {
		uc := &mockAuthUsecase{
			registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
				return nil, usecase.ErrEmailAlreadyExists
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"nama":"Andi","email":"andi@example.com","no_telp":"081234567890","kata_sandi":"secret123"}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("expected status 409, got %d", rec.Code)
		}
	})

	t.Run("409 Conflict on duplicate phone", func(t *testing.T) {
		uc := &mockAuthUsecase{
			registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
				return nil, usecase.ErrNoTelpAlreadyExists
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"nama":"Andi","email":"andi@example.com","no_telp":"081234567890","kata_sandi":"secret123"}`))
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("expected status 409, got %d", rec.Code)
		}
	})

	t.Run("400 Bad Request on invalid JSON and validation error", func(t *testing.T) {
		uc := &mockAuthUsecase{
			registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
				return nil, &usecase.ValidationError{Fields: map[string]string{"email": "invalid email"}}
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		badJSONReq := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString("{bad"))
		badJSONRec := httptest.NewRecorder()
		router.ServeHTTP(badJSONRec, badJSONReq)
		if badJSONRec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400 for bad JSON, got %d", badJSONRec.Code)
		}

		valReq := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"email":"bad"}`))
		valRec := httptest.NewRecorder()
		router.ServeHTTP(valRec, valReq)
		if valRec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400 for validation error, got %d", valRec.Code)
		}
	})

	t.Run("500 hides internal SQL error details", func(t *testing.T) {
		uc := &mockAuthUsecase{
			registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
				return nil, errors.New("Error 1045 (28000): raw sql error")
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"nama":"Andi","email":"andi@example.com","no_telp":"081234567890","kata_sandi":"secret123"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "raw sql error") {
			t.Fatalf("response must not leak raw SQL error: %s", rec.Body.String())
		}
	})
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("200 OK returns JWT token", func(t *testing.T) {
		uc := &mockAuthUsecase{
			loginFn: func(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
				return &models.LoginResponse{
					Token: "jwt.token.value",
					User:  models.User{ID: 1, Nama: "Andi", Email: "andi@example.com"},
					Toko:  &models.Toko{ID: 10, UserID: 1, NamaToko: "Toko Andi"},
				}, nil
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"andi@example.com","kata_sandi":"secret123"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp struct {
			Status bool                 `json:"status"`
			Data   models.LoginResponse `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.Data.Token != "jwt.token.value" {
			t.Fatalf("expected token='jwt.token.value', got %q", resp.Data.Token)
		}
	})

	t.Run("401 Unauthorized on invalid credentials", func(t *testing.T) {
		uc := &mockAuthUsecase{
			loginFn: func(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
				return nil, usecase.ErrInvalidCredentials
			},
		}
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(uc)})

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"andi@example.com","kata_sandi":"wrong"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected status 401, got %d", rec.Code)
		}
	})

	t.Run("400 Bad Request on invalid JSON", func(t *testing.T) {
		router := NewRouter(RouterConfig{AuthHandler: NewAuthHandler(&mockAuthUsecase{})})

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("{invalid"))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})
}
