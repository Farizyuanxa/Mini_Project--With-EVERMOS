package usecase

import (
	"context"
	"errors"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

// HealthUsecase provides application health status checks.
type HealthUsecase interface {
	Check(ctx context.Context) models.HealthResponse
}

type healthUsecase struct {
	repo repository.HealthRepository
}

// NewHealthUsecase creates a new HealthUsecase.
func NewHealthUsecase(repo repository.HealthRepository) HealthUsecase {
	return &healthUsecase{repo: repo}
}

// Check evaluates service and database availability.
func (u *healthUsecase) Check(ctx context.Context) models.HealthResponse {
	dbStatus := "connected"
	if err := u.repo.Ping(ctx); err != nil {
		if errors.Is(err, repository.ErrDBNotConfigured) {
			dbStatus = "not_configured"
		} else {
			dbStatus = "disconnected"
		}
	}

	return models.HealthResponse{
		Status:    "ok",
		Service:   "evermos-api",
		Database:  dbStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}
