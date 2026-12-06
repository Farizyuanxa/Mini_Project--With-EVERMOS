package http

import (
	"net/http"

	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

// HealthHandler handles health-check HTTP requests.
type HealthHandler struct {
	usecase usecase.HealthUsecase
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(uc usecase.HealthUsecase) *HealthHandler {
	return &HealthHandler{usecase: uc}
}

// Check handles GET /health and returns service health status.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	res := h.usecase.Check(r.Context())
	utils.WriteSuccess(w, http.StatusOK, "service is healthy", res)
}
