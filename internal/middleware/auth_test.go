package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evermos-api/pkg/utils"
)

func TestJWTMiddleware(t *testing.T) {
	jwtManager := utils.NewJWTManager("middleware-secret", time.Hour)

	protected := JWTMiddleware(jwtManager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, okUser := GetUserID(r.Context())
		tokoID, okToko := GetTokoID(r.Context())
		isAdmin := GetIsAdmin(r.Context())

		if !okUser || !okToko {
			t.Fatalf("expected user_id and toko_id in context, got okUser=%v okToko=%v", okUser, okToko)
		}
		utils.WriteSuccess(w, http.StatusOK, "ok", map[string]any{
			"user_id":  userID,
			"is_admin": isAdmin,
			"toko_id":  tokoID,
		})
	}))

	t.Run("valid bearer token injects user_id, is_admin, and toko_id", func(t *testing.T) {
		token, err := jwtManager.GenerateToken(15, true, 99)
		if err != nil {
			t.Fatalf("GenerateToken failed: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		protected.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp struct {
			Status bool `json:"status"`
			Data   struct {
				UserID  int  `json:"user_id"`
				IsAdmin bool `json:"is_admin"`
				TokoID  int  `json:"toko_id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.Data.UserID != 15 || !resp.Data.IsAdmin || resp.Data.TokoID != 99 {
			t.Fatalf("unexpected claims in response: %+v", resp.Data)
		}
	})

	cases := []struct {
		name   string
		header string
	}{
		{name: "missing header", header: ""},
		{name: "wrong scheme", header: "Basic abc123"},
		{name: "empty bearer token", header: "Bearer   "},
		{name: "invalid jwt", header: "Bearer invalid.jwt.token"},
	}

	for _, tc := range cases {
		t.Run(tc.name+" returns 401", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()

			protected.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status 401, got %d", rec.Code)
			}
		})
	}
}

func TestAdminOnlyMiddleware(t *testing.T) {
	jwtManager := utils.NewJWTManager("middleware-secret", time.Hour)

	adminRoute := JWTMiddleware(jwtManager)(AdminOnlyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		utils.WriteSuccess(w, http.StatusOK, "admin ok", nil)
	})))

	t.Run("non-admin returns 403", func(t *testing.T) {
		token, _ := jwtManager.GenerateToken(1, false, 10)
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		adminRoute.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected status 403, got %d", rec.Code)
		}
	})

	t.Run("admin returns 200", func(t *testing.T) {
		token, _ := jwtManager.GenerateToken(1, true, 10)
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		adminRoute.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
	})
}
