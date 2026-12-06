package usecase

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/utils"
)

type mockProdukRepo struct {
	listFn               func(ctx context.Context, filter models.ProdukFilter) ([]models.Produk, int64, error)
	findByIDFn           func(ctx context.Context, id int) (*models.Produk, error)
	findByIDForUpdateFn  func(ctx context.Context, id int) (*models.Produk, error)
	findByIDAndTokoIDFn  func(ctx context.Context, id, tokoID int) (*models.Produk, error)
	createFn             func(ctx context.Context, produk *models.Produk) error
	updateFn             func(ctx context.Context, produk *models.Produk) error
	deductStockFn        func(ctx context.Context, id, qty int) error
	deleteFn             func(ctx context.Context, id, tokoID int) error
	listPhotosByProdukFn func(ctx context.Context, produkID int) ([]models.FotoProduk, error)
	createPhotoFn        func(ctx context.Context, foto *models.FotoProduk) error
}

func (m *mockProdukRepo) List(ctx context.Context, filter models.ProdukFilter) ([]models.Produk, int64, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return []models.Produk{}, 0, nil
}

func (m *mockProdukRepo) FindByID(ctx context.Context, id int) (*models.Produk, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, repository.ErrNotFound
}

func (m *mockProdukRepo) FindByIDForUpdate(ctx context.Context, id int) (*models.Produk, error) {
	if m.findByIDForUpdateFn != nil {
		return m.findByIDForUpdateFn(ctx, id)
	}
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, repository.ErrNotFound
}

func (m *mockProdukRepo) FindByIDAndTokoID(ctx context.Context, id, tokoID int) (*models.Produk, error) {
	if m.findByIDAndTokoIDFn != nil {
		return m.findByIDAndTokoIDFn(ctx, id, tokoID)
	}
	return nil, repository.ErrNotFound
}

func (m *mockProdukRepo) Create(ctx context.Context, produk *models.Produk) error {
	if m.createFn != nil {
		return m.createFn(ctx, produk)
	}
	return nil
}

func (m *mockProdukRepo) UpdateByIDAndTokoID(ctx context.Context, produk *models.Produk) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, produk)
	}
	return nil
}

func (m *mockProdukRepo) DeductStock(ctx context.Context, id, qty int) error {
	if m.deductStockFn != nil {
		return m.deductStockFn(ctx, id, qty)
	}
	return nil
}

func (m *mockProdukRepo) DeleteByIDAndTokoID(ctx context.Context, id, tokoID int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id, tokoID)
	}
	return nil
}

func (m *mockProdukRepo) ListPhotosByProdukID(ctx context.Context, produkID int) ([]models.FotoProduk, error) {
	if m.listPhotosByProdukFn != nil {
		return m.listPhotosByProdukFn(ctx, produkID)
	}
	return []models.FotoProduk{}, nil
}

func (m *mockProdukRepo) CreatePhoto(ctx context.Context, foto *models.FotoProduk) error {
	if m.createPhotoFn != nil {
		return m.createPhotoFn(ctx, foto)
	}
	return nil
}

type mockFileStorage struct {
	saveFn   func(file utils.UploadedFile) (string, error)
	removeFn func(urlPath string) error
	removed  []string
}

func (m *mockFileStorage) SaveProductPhoto(file utils.UploadedFile) (string, error) {
	if m.saveFn != nil {
		return m.saveFn(file)
	}
	return "/uploads/" + file.Filename, nil
}

func (m *mockFileStorage) Remove(urlPath string) error {
	m.removed = append(m.removed, urlPath)
	if m.removeFn != nil {
		return m.removeFn(urlPath)
	}
	return nil
}

func TestProdukUsecase_ListAndGetByID(t *testing.T) {
	t.Run("List calculates pagination metadata with defaults", func(t *testing.T) {
		var capturedFilter models.ProdukFilter
		repo := &mockProdukRepo{
			listFn: func(ctx context.Context, filter models.ProdukFilter) ([]models.Produk, int64, error) {
				capturedFilter = filter
				return []models.Produk{{ID: 1, NamaProduk: "Gamis"}}, 23, nil
			},
		}
		uc := NewProdukUsecase(repo, &mockKategoriRepo{}, &mockFileStorage{})

		res, err := uc.List(context.Background(), models.ProdukFilter{})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		if capturedFilter.Page != 1 || capturedFilter.Limit != 10 {
			t.Fatalf("expected default page=1 limit=10, got page=%d limit=%d", capturedFilter.Page, capturedFilter.Limit)
		}
		if res.Pagination.TotalData != 23 || res.Pagination.TotalPage != 3 || res.Pagination.CurrentPage != 1 || res.Pagination.Limit != 10 {
			t.Fatalf("unexpected pagination metadata: %+v", res.Pagination)
		}
	})

	t.Run("GetByID returns product with attached foto_produk", func(t *testing.T) {
		repo := &mockProdukRepo{
			findByIDFn: func(ctx context.Context, id int) (*models.Produk, error) {
				return &models.Produk{ID: id, NamaProduk: "Tas Kulit"}, nil
			},
			listPhotosByProdukFn: func(ctx context.Context, produkID int) ([]models.FotoProduk, error) {
				return []models.FotoProduk{{ID: 1, ProdukID: produkID, URLFoto: "/uploads/a.jpg"}}, nil
			},
		}
		uc := NewProdukUsecase(repo, &mockKategoriRepo{}, &mockFileStorage{})

		detail, err := uc.GetByID(context.Background(), 9)
		if err != nil {
			t.Fatalf("GetByID failed: %v", err)
		}
		if detail.ID != 9 || len(detail.FotoProduk) != 1 {
			t.Fatalf("unexpected detail: %+v", detail)
		}
	})
}

func TestProdukUsecase_CRUDAndUploads(t *testing.T) {
	katRepo := &mockKategoriRepo{
		findByIDFn: func(ctx context.Context, id int) (*models.Kategori, error) {
			if id == 2 {
				return &models.Kategori{ID: 2, NamaKategori: "Fashion"}, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	validReq := models.ProdukRequest{
		KategoriID: 2,
		NamaProduk: "Hijab Voal",
		Harga:      75000,
		Stok:       20,
	}

	t.Run("Create binds toko_id from JWT and saves optional photos", func(t *testing.T) {
		storage := &mockFileStorage{}
		repo := &mockProdukRepo{
			createFn: func(ctx context.Context, p *models.Produk) error {
				p.ID = 44
				return nil
			},
			createPhotoFn: func(ctx context.Context, f *models.FotoProduk) error {
				f.ID = 100
				return nil
			},
		}
		uc := NewProdukUsecase(repo, katRepo, storage)

		photos := []utils.UploadedFile{
			{Filename: "front.jpg", Size: 4, Content: bytes.NewReader([]byte("img1"))},
			{Filename: "back.png", Size: 4, Content: bytes.NewReader([]byte("img2"))},
		}

		res, err := uc.Create(context.Background(), 12, validReq, photos)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if res.ID != 44 || res.TokoID != 12 || len(res.FotoProduk) != 2 {
			t.Fatalf("unexpected created product: %+v", res)
		}
	})

	t.Run("Anti-IDOR blocks Update, Delete, and UploadPhotos from another toko", func(t *testing.T) {
		repo := &mockProdukRepo{
			findByIDAndTokoIDFn: func(ctx context.Context, id, tokoID int) (*models.Produk, error) {
				if id == 44 && tokoID == 12 {
					return &models.Produk{ID: 44, TokoID: 12}, nil
				}
				return nil, repository.ErrNotFound
			},
			deleteFn: func(ctx context.Context, id, tokoID int) error {
				if id == 44 && tokoID == 12 {
					return nil
				}
				return repository.ErrNotFound
			},
		}
		uc := NewProdukUsecase(repo, katRepo, &mockFileStorage{})

		if _, err := uc.Update(context.Background(), 99, 44, validReq, nil); !errors.Is(err, ErrProdukNotFound) {
			t.Fatalf("expected ErrProdukNotFound on cross-toko Update, got %v", err)
		}
		if err := uc.Delete(context.Background(), 99, 44); !errors.Is(err, ErrProdukNotFound) {
			t.Fatalf("expected ErrProdukNotFound on cross-toko Delete, got %v", err)
		}
		if _, err := uc.UploadPhotos(context.Background(), 99, 44, []utils.UploadedFile{
			{Filename: "a.jpg", Size: 4, Content: bytes.NewReader([]byte("abcd"))},
		}); !errors.Is(err, ErrProdukNotFound) {
			t.Fatalf("expected ErrProdukNotFound on cross-toko UploadPhotos, got %v", err)
		}
	})

	t.Run("UploadPhotos cleans up already saved files when a later file fails", func(t *testing.T) {
		repo := &mockProdukRepo{
			findByIDAndTokoIDFn: func(ctx context.Context, id, tokoID int) (*models.Produk, error) {
				return &models.Produk{ID: id, TokoID: tokoID}, nil
			},
		}
		storage := &mockFileStorage{
			saveFn: func(file utils.UploadedFile) (string, error) {
				if file.Filename == "bad.exe" {
					return "", utils.ErrInvalidFileExtension
				}
				return "/uploads/saved_" + file.Filename, nil
			},
		}
		uc := NewProdukUsecase(repo, katRepo, storage)

		_, err := uc.UploadPhotos(context.Background(), 12, 44, []utils.UploadedFile{
			{Filename: "ok.jpg", Size: 4, Content: bytes.NewReader([]byte("img1"))},
			{Filename: "bad.exe", Size: 4, Content: bytes.NewReader([]byte("bad!"))},
		})
		if !errors.Is(err, utils.ErrInvalidFileExtension) {
			t.Fatalf("expected ErrInvalidFileExtension, got %v", err)
		}
		if len(storage.removed) != 1 || storage.removed[0] != "/uploads/saved_ok.jpg" {
			t.Fatalf("expected saved file to be cleaned up, got removed=%v", storage.removed)
		}
	})
}
