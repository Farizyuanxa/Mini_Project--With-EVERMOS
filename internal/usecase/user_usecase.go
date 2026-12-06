package usecase

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

// ErrUserNotFound indicates that the authenticated user no longer exists.
var ErrUserNotFound = errors.New("user not found")

// UserUsecase defines profile read and update workflows for the authenticated user.
type UserUsecase interface {
	GetProfile(ctx context.Context, userID int) (*models.UserProfileResponse, error)
	UpdateProfile(ctx context.Context, userID int, req models.UpdateProfileRequest) (*models.UserProfileResponse, error)
}

type userUsecase struct {
	userRepo repository.UserRepository
	tokoRepo repository.TokoRepository
}

// NewUserUsecase creates a new UserUsecase.
func NewUserUsecase(userRepo repository.UserRepository, tokoRepo repository.TokoRepository) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
		tokoRepo: tokoRepo,
	}
}

// GetProfile returns the authenticated user's profile along with their store details.
func (u *userUsecase) GetProfile(ctx context.Context, userID int) (*models.UserProfileResponse, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("find user profile: %w", err)
	}

	toko, err := u.tokoRepo.FindByUserID(ctx, userID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find user toko: %w", err)
	}

	return &models.UserProfileResponse{
		User: *user,
		Toko: toko,
	}, nil
}

// UpdateProfile updates nama, email, and/or no_telp for the authenticated user.
func (u *userUsecase) UpdateProfile(ctx context.Context, userID int, req models.UpdateProfileRequest) (*models.UserProfileResponse, error) {
	nama := strings.TrimSpace(req.Nama)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	noTelp := strings.TrimSpace(req.NoTelp)

	if err := validateUpdateProfileInput(nama, email, noTelp); err != nil {
		return nil, err
	}

	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("find user for update: %w", err)
	}

	if email != "" && email != user.Email {
		exists, err := u.userRepo.ExistsByEmailExcludingID(ctx, email, userID)
		if err != nil {
			return nil, fmt.Errorf("check duplicate email: %w", err)
		}
		if exists {
			return nil, ErrEmailAlreadyExists
		}
		user.Email = email
	}

	if noTelp != "" && noTelp != user.NoTelp {
		exists, err := u.userRepo.ExistsByNoTelpExcludingID(ctx, noTelp, userID)
		if err != nil {
			return nil, fmt.Errorf("check duplicate phone: %w", err)
		}
		if exists {
			return nil, ErrNoTelpAlreadyExists
		}
		user.NoTelp = noTelp
	}

	if nama != "" {
		user.Nama = nama
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateEmail):
			return nil, ErrEmailAlreadyExists
		case errors.Is(err, repository.ErrDuplicateNoTelp):
			return nil, ErrNoTelpAlreadyExists
		default:
			return nil, fmt.Errorf("update user profile: %w", err)
		}
	}

	toko, err := u.tokoRepo.FindByUserID(ctx, userID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find user toko: %w", err)
	}

	return &models.UserProfileResponse{
		User: *user,
		Toko: toko,
	}, nil
}

func validateUpdateProfileInput(nama, email, noTelp string) error {
	fields := make(map[string]string)

	if nama == "" && email == "" && noTelp == "" {
		fields["profile"] = "at least one of nama, email, or no_telp is required"
		return &ValidationError{Fields: fields}
	}

	if email != "" {
		if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
			fields["email"] = "invalid email format"
		}
	}

	if noTelp != "" && !isValidPhoneNumber(noTelp) {
		fields["no_telp"] = "no_telp must be 8-20 characters and contain only digits (optional leading +)"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
