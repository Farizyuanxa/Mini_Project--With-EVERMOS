package usecase

import (
	"context"
	"errors"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

func TestUserUsecase_GetProfile(t *testing.T) {
	t.Run("returns user and toko", func(t *testing.T) {
		userRepo := &mockUserRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.User, error) {
				return &models.User{ID: id, Nama: "Andi", Email: "andi@example.com", NoTelp: "081234567890"}, nil
			},
		}
		tokoRepo := &mockTokoRepo{
			findByUserIDFn: func(ctx context.Context, userID int) (*models.Toko, error) {
				return &models.Toko{ID: 12, UserID: userID, NamaToko: "Toko Andi"}, nil
			},
		}

		uc := NewUserUsecase(userRepo, tokoRepo)
		res, err := uc.GetProfile(context.Background(), 5)
		if err != nil {
			t.Fatalf("GetProfile failed: %v", err)
		}
		if res.User.ID != 5 || res.Toko == nil || res.Toko.ID != 12 {
			t.Fatalf("unexpected profile response: %+v", res)
		}
	})

	t.Run("maps missing user to ErrUserNotFound", func(t *testing.T) {
		uc := NewUserUsecase(&mockUserRepo{}, &mockTokoRepo{})
		_, err := uc.GetProfile(context.Background(), 999)
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestUserUsecase_UpdateProfile(t *testing.T) {
	t.Run("updates nama, email, no_telp successfully", func(t *testing.T) {
		current := &models.User{
			ID:     5,
			Nama:   "Andi",
			Email:  "andi@example.com",
			NoTelp: "081234567890",
		}
		var updated *models.User

		userRepo := &mockUserRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.User, error) {
				copyU := *current
				return &copyU, nil
			},
			updateFn: func(ctx context.Context, user *models.User) error {
				copyU := *user
				updated = &copyU
				return nil
			},
		}
		tokoRepo := &mockTokoRepo{
			findByUserIDFn: func(ctx context.Context, userID int) (*models.Toko, error) {
				return &models.Toko{ID: 12, UserID: userID, NamaToko: "Toko Andi"}, nil
			},
		}

		uc := NewUserUsecase(userRepo, tokoRepo)
		res, err := uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{
			Nama:   "Andi Wijaya",
			Email:  "ANDI.NEW@Example.com",
			NoTelp: "081299998888",
		})
		if err != nil {
			t.Fatalf("UpdateProfile failed: %v", err)
		}
		if updated == nil || res.User.Nama != "Andi Wijaya" || res.User.Email != "andi.new@example.com" || res.User.NoTelp != "081299998888" {
			t.Fatalf("unexpected updated user: %+v", res.User)
		}
	})

	t.Run("returns ErrEmailAlreadyExists when email taken by another user", func(t *testing.T) {
		userRepo := &mockUserRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.User, error) {
				return &models.User{ID: id, Nama: "Andi", Email: "andi@example.com", NoTelp: "081234567890"}, nil
			},
			existsByEmailExcludingIDFn: func(ctx context.Context, email string, excludeID int) (bool, error) {
				return true, nil
			},
		}

		uc := NewUserUsecase(userRepo, &mockTokoRepo{})
		_, err := uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{
			Email: "taken@example.com",
		})
		if !errors.Is(err, ErrEmailAlreadyExists) {
			t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
		}
	})

	t.Run("returns ErrNoTelpAlreadyExists when phone taken by another user", func(t *testing.T) {
		userRepo := &mockUserRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.User, error) {
				return &models.User{ID: id, Nama: "Andi", Email: "andi@example.com", NoTelp: "081234567890"}, nil
			},
			existsByNoTelpExclIDFn: func(ctx context.Context, noTelp string, excludeID int) (bool, error) {
				return true, nil
			},
		}

		uc := NewUserUsecase(userRepo, &mockTokoRepo{})
		_, err := uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{
			NoTelp: "081111222333",
		})
		if !errors.Is(err, ErrNoTelpAlreadyExists) {
			t.Fatalf("expected ErrNoTelpAlreadyExists, got %v", err)
		}
	})

	t.Run("rejects empty or invalid update payload", func(t *testing.T) {
		uc := NewUserUsecase(&mockUserRepo{}, &mockTokoRepo{})

		_, err := uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{})
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError for empty payload, got %v", err)
		}

		_, err = uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{
			Email:  "invalid-email",
			NoTelp: "123",
		})
		if !errors.As(err, &valErr) || valErr.Fields["email"] == "" || valErr.Fields["no_telp"] == "" {
			t.Fatalf("expected email and no_telp validation errors, got %v", err)
		}
	})

	t.Run("maps ErrNotFound on missing user", func(t *testing.T) {
		userRepo := &mockUserRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.User, error) {
				return nil, repository.ErrNotFound
			},
		}
		uc := NewUserUsecase(userRepo, &mockTokoRepo{})
		_, err := uc.UpdateProfile(context.Background(), 5, models.UpdateProfileRequest{Nama: "Baru"})
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}
