package http

import (
	"errors"
	"net/http"
	"strings"

	"evermos-api/pkg/emsifa"
	"evermos-api/pkg/utils"
)

// WilayahHandler exposes proxy HTTP endpoints for EMSIFA Indonesian regional data.
type WilayahHandler struct {
	client emsifa.Client
}

// NewWilayahHandler constructs a WilayahHandler.
func NewWilayahHandler(client emsifa.Client) *WilayahHandler {
	return &WilayahHandler{client: client}
}

// GetProvinces handles GET /wilayah/provinsi.
func (h *WilayahHandler) GetProvinces(w http.ResponseWriter, r *http.Request) {
	if h.client == nil {
		utils.WriteError(w, http.StatusBadGateway, "wilayah unavailable", "wilayah client is not configured")
		return
	}

	provinces, err := h.client.GetProvinces(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusBadGateway, "wilayah upstream error", "failed to fetch provinces")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "provinces retrieved", provinces)
}

// GetRegencies handles GET /wilayah/kota/{provinsi_id}.
func (h *WilayahHandler) GetRegencies(w http.ResponseWriter, r *http.Request) {
	if h.client == nil {
		utils.WriteError(w, http.StatusBadGateway, "wilayah unavailable", "wilayah client is not configured")
		return
	}

	provinceID := strings.TrimSpace(r.PathValue("provinsi_id"))
	if provinceID == "" {
		utils.WriteError(w, http.StatusBadRequest, "invalid request", "provinsi_id is required")
		return
	}

	regencies, err := h.client.GetRegencies(r.Context(), provinceID)
	if err != nil {
		if errors.Is(err, emsifa.ErrProvinceNotFound) {
			utils.WriteError(w, http.StatusNotFound, "not found", "province not found")
			return
		}
		utils.WriteError(w, http.StatusBadGateway, "wilayah upstream error", "failed to fetch regencies")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "regencies retrieved", regencies)
}
