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

// AuthHandler handles HTTP requests for user registration and authentication.
type AuthHandler struct {
	usecase usecase.AuthUsecase
}

// NewAuthHandler constructs a new AuthHandler.
func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{usecase: uc}
}

// Register handles POST /auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	res, err := h.usecase.Register(r.Context(), req)
	if err != nil {
		handleAuthError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "user registered successfully", res)
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", "request body must be valid JSON")
		return
	}

	res, err := h.usecase.Login(r.Context(), req)
	if err != nil {
		handleAuthError(w, err)
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "login successful", res)
}

func handleAuthError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrEmailAlreadyExists):
		utils.WriteError(w, http.StatusConflict, "registration conflict", err.Error())
	case errors.Is(err, usecase.ErrNoTelpAlreadyExists):
		utils.WriteError(w, http.StatusConflict, "registration conflict", err.Error())
	case errors.Is(err, usecase.ErrInvalidCredentials):
		utils.WriteError(w, http.StatusUnauthorized, "unauthorized", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
