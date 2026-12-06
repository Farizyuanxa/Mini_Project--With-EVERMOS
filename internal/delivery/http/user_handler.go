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

// UserHandler handles HTTP requests for user profile endpoints.
type UserHandler struct {
	usecase usecase.UserUsecase
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(uc usecase.UserUsecase) *UserHandler {
	return &UserHandler{usecase: uc}
}

// GetProfile handles GET /user/profile.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	profile, err := h.usecase.GetProfile(r.Context(), userID)
	if err != nil {
		handleUserError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "user profile retrieved", profile)
}

// UpdateProfile handles PUT /user/profile.
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", "user context missing")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	profile, err := h.usecase.UpdateProfile(r.Context(), userID, req)
	if err != nil {
		handleUserError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "user profile updated", profile)
}

func handleUserError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrUserNotFound):
		utils.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, usecase.ErrEmailAlreadyExists), errors.Is(err, usecase.ErrNoTelpAlreadyExists):
		utils.WriteError(w, http.StatusConflict, "profile conflict", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
