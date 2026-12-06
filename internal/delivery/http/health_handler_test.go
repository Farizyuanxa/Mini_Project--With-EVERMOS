package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
)

type healthAPIResponse struct {
	Status  bool                  `json:"status"`
	Message string                `json:"message"`
	Data    models.HealthResponse `json:"data"`
}

func TestHealthEndpoint(t *testing.T) {
	repo := repository.NewMySQLHealthRepository(nil)
	uc := usecase.NewHealthUsecase(repo)
	handler := NewHealthHandler(uc)
	router := NewRouter(RouterConfig{HealthHandler: handler})

	t.Run("GET /health returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var body healthAPIResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode JSON response: %v", err)
		}

		if !body.Status {
			t.Fatalf("expected status=true, got false")
		}
		if body.Data.Status != "ok" {
			t.Fatalf("expected data.status='ok', got %q", body.Data.Status)
		}
		if body.Data.Service != "evermos-api" {
			t.Fatalf("expected data.service='evermos-api', got %q", body.Data.Service)
		}
		if body.Data.Database != "not_configured" {
			t.Fatalf("expected data.database='not_configured', got %q", body.Data.Database)
		}
	})

	t.Run("POST /health returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/health", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status 405, got %d", rec.Code)
		}
	})
}
