package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"evermos-api/internal/middleware"
	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

// AlamatHandler handles HTTP requests for user shipping address CRUD endpoints.
type AlamatHandler struct {
	usecase usecase.AlamatUsecase
}

// NewAlamatHandler constructs an AlamatHandler.
func NewAlamatHandler(uc usecase.AlamatUsecase) *AlamatHandler {
	return &AlamatHandler{usecase: uc}
}

// List handles GET /alamat.
func (h *AlamatHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	list, err := h.usecase.List(r.Context(), userID)
	if err != nil {
		handleAlamatError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "alamat list retrieved", list)
}

// GetByID handles GET /alamat/{id}.
func (h *AlamatHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	alamatID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid alamat id", "id must be a positive integer")
		return
	}

	alamat, err := h.usecase.GetByID(r.Context(), userID, alamatID)
	if err != nil {
		handleAlamatError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "alamat retrieved", alamat)
}

// Create handles POST /alamat.
func (h *AlamatHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.AlamatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	created, err := h.usecase.Create(r.Context(), userID, req)
	if err != nil {
		handleAlamatError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "alamat created", created)
}

// Update handles PUT /alamat/{id}.
func (h *AlamatHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	alamatID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid alamat id", "id must be a positive integer")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.AlamatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	updated, err := h.usecase.Update(r.Context(), userID, alamatID, req)
	if err != nil {
		handleAlamatError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "alamat updated", updated)
}

// Delete handles DELETE /alamat/{id}.
func (h *AlamatHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	alamatID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid alamat id", "id must be a positive integer")
		return
	}

	if err := h.usecase.Delete(r.Context(), userID, alamatID); err != nil {
		handleAlamatError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "alamat deleted", nil)
}

func parsePositiveID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func handleAlamatError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrInvalidProvince), errors.Is(err, usecase.ErrInvalidRegency):
		utils.WriteError(w, http.StatusBadRequest, "invalid wilayah", err.Error())
	case errors.Is(err, usecase.ErrAlamatNotFound):
		utils.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, usecase.ErrWilayahUnavailable):
		utils.WriteError(w, http.StatusBadGateway, "wilayah upstream error", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
