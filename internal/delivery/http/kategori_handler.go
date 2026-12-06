package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

// KategoriHandler handles HTTP requests for product category endpoints.
type KategoriHandler struct {
	usecase usecase.KategoriUsecase
}

// NewKategoriHandler constructs a KategoriHandler.
func NewKategoriHandler(uc usecase.KategoriUsecase) *KategoriHandler {
	return &KategoriHandler{usecase: uc}
}

// List handles GET /kategori (public).
func (h *KategoriHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.usecase.List(r.Context())
	if err != nil {
		handleKategoriError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "kategori list retrieved", items)
}

// GetByID handles GET /kategori/{id} (public).
func (h *KategoriHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid kategori id", "id must be a positive integer")
		return
	}

	item, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		handleKategoriError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "kategori retrieved", item)
}

// Create handles POST /kategori (admin only).
func (h *KategoriHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.KategoriRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	created, err := h.usecase.Create(r.Context(), req)
	if err != nil {
		handleKategoriError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusCreated, "kategori created", created)
}

// Update handles PUT /kategori/{id} (admin only).
func (h *KategoriHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid kategori id", "id must be a positive integer")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.KategoriRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, req)
	if err != nil {
		handleKategoriError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "kategori updated", updated)
}

// Delete handles DELETE /kategori/{id} (admin only).
func (h *KategoriHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid kategori id", "id must be a positive integer")
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		handleKategoriError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "kategori deleted", nil)
}

func handleKategoriError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrKategoriNotFound):
		utils.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, usecase.ErrKategoriAlreadyExists), errors.Is(err, usecase.ErrKategoriInUse):
		utils.WriteError(w, http.StatusConflict, "kategori conflict", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
