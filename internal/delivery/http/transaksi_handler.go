package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"evermos-api/internal/middleware"
	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

// TransaksiHandler handles HTTP requests for checkout and transaction history endpoints.
type TransaksiHandler struct {
	usecase usecase.TransaksiUsecase
}

// NewTransaksiHandler constructs a TransaksiHandler.
func NewTransaksiHandler(uc usecase.TransaksiUsecase) *TransaksiHandler {
	return &TransaksiHandler{usecase: uc}
}

// Checkout handles POST /transaksi.
func (h *TransaksiHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	res, err := h.usecase.Checkout(r.Context(), userID, req)
	if err != nil {
		handleTransaksiError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "transaksi created", res)
}

// List handles GET /transaksi.
func (h *TransaksiHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	items, err := h.usecase.List(r.Context(), userID)
	if err != nil {
		handleTransaksiError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "transaksi list retrieved", items)
}

// GetByID handles GET /transaksi/{id}.
func (h *TransaksiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	transaksiID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid transaksi id", "id must be a positive integer")
		return
	}

	detail, err := h.usecase.GetByID(r.Context(), userID, transaksiID)
	if err != nil {
		handleTransaksiError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "transaksi retrieved", detail)
}

func handleTransaksiError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrInsufficientStock):
		utils.WriteError(w, http.StatusBadRequest, "checkout failed", err.Error())
	case errors.Is(err, usecase.ErrAlamatNotFound),
		errors.Is(err, usecase.ErrProdukNotFound),
		errors.Is(err, usecase.ErrTransaksiNotFound):
		utils.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
