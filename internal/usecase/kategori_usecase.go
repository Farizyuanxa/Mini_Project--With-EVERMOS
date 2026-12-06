package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

var (
	// ErrKategoriNotFound indicates the requested category does not exist.
	ErrKategoriNotFound = errors.New("kategori not found")
	// ErrKategoriAlreadyExists indicates a category with the same name already exists.
	ErrKategoriAlreadyExists = errors.New("kategori already exists")
	// ErrKategoriInUse indicates a category cannot be deleted because products still reference it.
	ErrKategoriInUse = errors.New("kategori is still used by existing produk")
)

// KategoriUsecase defines CRUD operations for product categories.
type KategoriUsecase interface {
	List(ctx context.Context) ([]models.Kategori, error)
	GetByID(ctx context.Context, id int) (*models.Kategori, error)
	Create(ctx context.Context, req models.KategoriRequest) (*models.Kategori, error)
	Update(ctx context.Context, id int, req models.KategoriRequest) (*models.Kategori, error)
	Delete(ctx context.Context, id int) error
}

type kategoriUsecase struct {
	repo repository.KategoriRepository
}

// NewKategoriUsecase constructs a KategoriUsecase.
func NewKategoriUsecase(repo repository.KategoriRepository) KategoriUsecase {
	return &kategoriUsecase{repo: repo}
}

// List returns all categories.
func (u *kategoriUsecase) List(ctx context.Context) ([]models.Kategori, error) {
	items, err := u.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list kategori: %w", err)
	}
	return items, nil
}

// GetByID returns a category by ID.
func (u *kategoriUsecase) GetByID(ctx context.Context, id int) (*models.Kategori, error) {
	item, err := u.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrKategoriNotFound
		}
		return nil, fmt.Errorf("get kategori: %w", err)
	}
	return item, nil
}

// Create creates a new category after checking name validity and uniqueness.
func (u *kategoriUsecase) Create(ctx context.Context, req models.KategoriRequest) (*models.Kategori, error) {
	nama := strings.TrimSpace(req.NamaKategori)
	if nama == "" {
		return nil, &ValidationError{Fields: map[string]string{"nama_kategori": "nama_kategori is required"}}
	}

	exists, err := u.repo.ExistsByName(ctx, nama)
	if err != nil {
		return nil, fmt.Errorf("check kategori duplicate: %w", err)
	}
	if exists {
		return nil, ErrKategoriAlreadyExists
	}

	item := &models.Kategori{NamaKategori: nama}
	if err := u.repo.Create(ctx, item); err != nil {
		if errors.Is(err, repository.ErrDuplicateKategori) {
			return nil, ErrKategoriAlreadyExists
		}
		return nil, fmt.Errorf("create kategori: %w", err)
	}
	return item, nil
}

// Update updates an existing category name.
func (u *kategoriUsecase) Update(ctx context.Context, id int, req models.KategoriRequest) (*models.Kategori, error) {
	nama := strings.TrimSpace(req.NamaKategori)
	if nama == "" {
		return nil, &ValidationError{Fields: map[string]string{"nama_kategori": "nama_kategori is required"}}
	}

	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrKategoriNotFound
		}
		return nil, fmt.Errorf("find kategori for update: %w", err)
	}

	if nama != existing.NamaKategori {
		exists, err := u.repo.ExistsByNameExcludingID(ctx, nama, id)
		if err != nil {
			return nil, fmt.Errorf("check kategori duplicate: %w", err)
		}
		if exists {
			return nil, ErrKategoriAlreadyExists
		}
	}

	existing.NamaKategori = nama
	if err := u.repo.Update(ctx, existing); err != nil {
		if errors.Is(err, repository.ErrDuplicateKategori) {
			return nil, ErrKategoriAlreadyExists
		}
		return nil, fmt.Errorf("update kategori: %w", err)
	}
	return existing, nil
}

// Delete removes a category by ID.
func (u *kategoriUsecase) Delete(ctx context.Context, id int) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return ErrKategoriNotFound
		case errors.Is(err, repository.ErrForeignKeyConstraint):
			return ErrKategoriInUse
		default:
			return fmt.Errorf("delete kategori: %w", err)
		}
	}
	return nil
}
