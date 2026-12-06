package usecase

import (
	"context"
	"errors"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/emsifa"
)

type mockAlamatRepo struct {
	listFn   func(ctx context.Context, userID int) ([]models.Alamat, error)
	findFn   func(ctx context.Context, id, userID int) (*models.Alamat, error)
	createFn func(ctx context.Context, alamat *models.Alamat) error
	updateFn func(ctx context.Context, alamat *models.Alamat) error
	deleteFn func(ctx context.Context, id, userID int) error
}

func (m *mockAlamatRepo) ListByUserID(ctx context.Context, userID int) ([]models.Alamat, error) {
	if m.listFn != nil {
		return m.listFn(ctx, userID)
	}
	return []models.Alamat{}, nil
}

func (m *mockAlamatRepo) FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Alamat, error) {
	if m.findFn != nil {
		return m.findFn(ctx, id, userID)
	}
	return nil, repository.ErrNotFound
}

func (m *mockAlamatRepo) Create(ctx context.Context, alamat *models.Alamat) error {
	if m.createFn != nil {
		return m.createFn(ctx, alamat)
	}
	return nil
}

func (m *mockAlamatRepo) UpdateByIDAndUserID(ctx context.Context, alamat *models.Alamat) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, alamat)
	}
	return nil
}

func (m *mockAlamatRepo) DeleteByIDAndUserID(ctx context.Context, id, userID int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id, userID)
	}
	return nil
}

type mockEmsifaClient struct {
	validateFn func(ctx context.Context, provinceID, regencyID string) (string, string, error)
}

func (m *mockEmsifaClient) GetProvinces(ctx context.Context) ([]emsifa.Province, error) {
	return nil, nil
}

func (m *mockEmsifaClient) GetRegencies(ctx context.Context, provinceID string) ([]emsifa.Regency, error) {
	return nil, nil
}

func (m *mockEmsifaClient) ValidateProvinceAndRegency(ctx context.Context, provinceID, regencyID string) (string, string, error) {
	if m.validateFn != nil {
		return m.validateFn(ctx, provinceID, regencyID)
	}
	return "JAWA BARAT", "KOTA BANDUNG", nil
}

func TestAlamatUsecase_CRUDAndAntiIDOR(t *testing.T) {
	validReq := models.AlamatRequest{
		JudulAlamat:    "Rumah Utama",
		NamaPenerima:   "Budi",
		NoTelpPenerima: "081234567890",
		DetailAlamat:   "Jl. Asia Afrika No. 10",
		IDProvinsi:     "32",
		IDKota:         "3273",
	}

	t.Run("Create auto-fills nama_provinsi and nama_kota via EMSIFA", func(t *testing.T) {
		repo := &mockAlamatRepo{
			createFn: func(ctx context.Context, alamat *models.Alamat) error {
				alamat.ID = 88
				return nil
			},
		}
		uc := NewAlamatUsecase(repo, &mockEmsifaClient{})

		created, err := uc.Create(context.Background(), 7, validReq)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if created.ID != 88 || created.UserID != 7 {
			t.Fatalf("unexpected id/user_id: %+v", created)
		}
		if created.NamaProvinsi != "JAWA BARAT" || created.NamaKota != "KOTA BANDUNG" {
			t.Fatalf("expected auto-filled region names, got prov=%q kota=%q", created.NamaProvinsi, created.NamaKota)
		}
	})

	t.Run("Create rejects invalid province or regency from EMSIFA", func(t *testing.T) {
		ucProv := NewAlamatUsecase(&mockAlamatRepo{}, &mockEmsifaClient{
			validateFn: func(ctx context.Context, p, r string) (string, string, error) {
				return "", "", emsifa.ErrProvinceNotFound
			},
		})
		if _, err := ucProv.Create(context.Background(), 7, validReq); !errors.Is(err, ErrInvalidProvince) {
			t.Fatalf("expected ErrInvalidProvince, got %v", err)
		}

		ucReg := NewAlamatUsecase(&mockAlamatRepo{}, &mockEmsifaClient{
			validateFn: func(ctx context.Context, p, r string) (string, string, error) {
				return "", "", emsifa.ErrRegencyNotFound
			},
		})
		if _, err := ucReg.Create(context.Background(), 7, validReq); !errors.Is(err, ErrInvalidRegency) {
			t.Fatalf("expected ErrInvalidRegency, got %v", err)
		}
	})

	t.Run("GetByID and Update and Delete enforce ownership (Anti-IDOR)", func(t *testing.T) {
		ownerID := 7
		otherID := 99
		stored := &models.Alamat{
			ID:     15,
			UserID: ownerID,
		}

		repo := &mockAlamatRepo{
			findFn: func(ctx context.Context, id, userID int) (*models.Alamat, error) {
				if id == stored.ID && userID == stored.UserID {
					copyA := *stored
					return &copyA, nil
				}
				return nil, repository.ErrNotFound
			},
			deleteFn: func(ctx context.Context, id, userID int) error {
				if id == stored.ID && userID == stored.UserID {
					return nil
				}
				return repository.ErrNotFound
			},
		}

		uc := NewAlamatUsecase(repo, &mockEmsifaClient{})

		if _, err := uc.GetByID(context.Background(), otherID, 15); !errors.Is(err, ErrAlamatNotFound) {
			t.Fatalf("expected ErrAlamatNotFound for non-owner GetByID, got %v", err)
		}

		if _, err := uc.Update(context.Background(), otherID, 15, validReq); !errors.Is(err, ErrAlamatNotFound) {
			t.Fatalf("expected ErrAlamatNotFound for non-owner Update, got %v", err)
		}

		if err := uc.Delete(context.Background(), otherID, 15); !errors.Is(err, ErrAlamatNotFound) {
			t.Fatalf("expected ErrAlamatNotFound for non-owner Delete, got %v", err)
		}

		updated, err := uc.Update(context.Background(), ownerID, 15, validReq)
		if err != nil {
			t.Fatalf("owner Update failed: %v", err)
		}
		if updated.NamaProvinsi != "JAWA BARAT" || updated.NamaKota != "KOTA BANDUNG" {
			t.Fatalf("expected updated region names, got %+v", updated)
		}

		if err := uc.Delete(context.Background(), ownerID, 15); err != nil {
			t.Fatalf("owner Delete failed: %v", err)
		}
	})
}
