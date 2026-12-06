package usecase

import (
	"context"
	"errors"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

type mockKategoriRepo struct {
	listFn                    func(ctx context.Context) ([]models.Kategori, error)
	findByIDFn                func(ctx context.Context, id int) (*models.Kategori, error)
	existsByNameFn            func(ctx context.Context, name string) (bool, error)
	existsByNameExcludingIDFn func(ctx context.Context, name string, excludeID int) (bool, error)
	createFn                  func(ctx context.Context, kategori *models.Kategori) error
	updateFn                  func(ctx context.Context, kategori *models.Kategori) error
	deleteFn                  func(ctx context.Context, id int) error
}

func (m *mockKategoriRepo) List(ctx context.Context) ([]models.Kategori, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return []models.Kategori{}, nil
}

func (m *mockKategoriRepo) FindByID(ctx context.Context, id int) (*models.Kategori, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, repository.ErrNotFound
}

func (m *mockKategoriRepo) ExistsByName(ctx context.Context, name string) (bool, error) {
	if m.existsByNameFn != nil {
		return m.existsByNameFn(ctx, name)
	}
	return false, nil
}

func (m *mockKategoriRepo) ExistsByNameExcludingID(ctx context.Context, name string, excludeID int) (bool, error) {
	if m.existsByNameExcludingIDFn != nil {
		return m.existsByNameExcludingIDFn(ctx, name, excludeID)
	}
	return false, nil
}

func (m *mockKategoriRepo) Create(ctx context.Context, kategori *models.Kategori) error {
	if m.createFn != nil {
		return m.createFn(ctx, kategori)
	}
	return nil
}

func (m *mockKategoriRepo) Update(ctx context.Context, kategori *models.Kategori) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, kategori)
	}
	return nil
}

func (m *mockKategoriRepo) Delete(ctx context.Context, id int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func TestKategoriUsecase(t *testing.T) {
	t.Run("Create succeeds and trims whitespace", func(t *testing.T) {
		repo := &mockKategoriRepo{
			createFn: func(ctx context.Context, k *models.Kategori) error {
				k.ID = 3
				return nil
			},
		}
		uc := NewKategoriUsecase(repo)
		created, err := uc.Create(context.Background(), models.KategoriRequest{NamaKategori: "  Busana Muslim  "})
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if created.ID != 3 || created.NamaKategori != "Busana Muslim" {
			t.Fatalf("unexpected kategori: %+v", created)
		}
	})

	t.Run("Create rejects empty or duplicate kategori", func(t *testing.T) {
		uc := NewKategoriUsecase(&mockKategoriRepo{
			existsByNameFn: func(ctx context.Context, name string) (bool, error) {
				return true, nil
			},
		})

		var valErr *ValidationError
		if _, err := uc.Create(context.Background(), models.KategoriRequest{NamaKategori: "   "}); !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}

		if _, err := uc.Create(context.Background(), models.KategoriRequest{NamaKategori: "Elektronik"}); !errors.Is(err, ErrKategoriAlreadyExists) {
			t.Fatalf("expected ErrKategoriAlreadyExists, got %v", err)
		}
	})

	t.Run("GetByID and Update and Delete map errors cleanly", func(t *testing.T) {
		uc := NewKategoriUsecase(&mockKategoriRepo{
			deleteFn: func(ctx context.Context, id int) error {
				if id == 1 {
					return repository.ErrForeignKeyConstraint
				}
				return repository.ErrNotFound
			},
		})

		if _, err := uc.GetByID(context.Background(), 99); !errors.Is(err, ErrKategoriNotFound) {
			t.Fatalf("expected ErrKategoriNotFound, got %v", err)
		}
		if _, err := uc.Update(context.Background(), 99, models.KategoriRequest{NamaKategori: "Baru"}); !errors.Is(err, ErrKategoriNotFound) {
			t.Fatalf("expected ErrKategoriNotFound, got %v", err)
		}
		if err := uc.Delete(context.Background(), 1); !errors.Is(err, ErrKategoriInUse) {
			t.Fatalf("expected ErrKategoriInUse, got %v", err)
		}
		if err := uc.Delete(context.Background(), 2); !errors.Is(err, ErrKategoriNotFound) {
			t.Fatalf("expected ErrKategoriNotFound, got %v", err)
		}
	})
}
