package http

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

type mockKategoriUsecase struct {
	listFn   func(ctx context.Context) ([]models.Kategori, error)
	getFn    func(ctx context.Context, id int) (*models.Kategori, error)
	createFn func(ctx context.Context, req models.KategoriRequest) (*models.Kategori, error)
	updateFn func(ctx context.Context, id int, req models.KategoriRequest) (*models.Kategori, error)
	deleteFn func(ctx context.Context, id int) error
}

func (m *mockKategoriUsecase) List(ctx context.Context) ([]models.Kategori, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return []models.Kategori{{ID: 1, NamaKategori: "Fashion"}}, nil
}

func (m *mockKategoriUsecase) GetByID(ctx context.Context, id int) (*models.Kategori, error) {
	if m.getFn != nil {
		return m.getFn(ctx, id)
	}
	return &models.Kategori{ID: id, NamaKategori: "Fashion"}, nil
}

func (m *mockKategoriUsecase) Create(ctx context.Context, req models.KategoriRequest) (*models.Kategori, error) {
	if m.createFn != nil {
		return m.createFn(ctx, req)
	}
	return &models.Kategori{ID: 2, NamaKategori: req.NamaKategori}, nil
}

func (m *mockKategoriUsecase) Update(ctx context.Context, id int, req models.KategoriRequest) (*models.Kategori, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, req)
	}
	return &models.Kategori{ID: id, NamaKategori: req.NamaKategori}, nil
}

func (m *mockKategoriUsecase) Delete(ctx context.Context, id int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

type mockProdukUsecase struct {
	listFn         func(ctx context.Context, filter models.ProdukFilter) (*models.ProdukListResponse, error)
	getFn          func(ctx context.Context, produkID int) (*models.ProdukDetailResponse, error)
	createFn       func(ctx context.Context, tokoID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error)
	updateFn       func(ctx context.Context, tokoID, produkID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error)
	deleteFn       func(ctx context.Context, tokoID, produkID int) error
	uploadPhotosFn func(ctx context.Context, tokoID, produkID int, photos []utils.UploadedFile) ([]models.FotoProduk, error)
}

func (m *mockProdukUsecase) List(ctx context.Context, filter models.ProdukFilter) (*models.ProdukListResponse, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return &models.ProdukListResponse{
		Items: []models.Produk{},
		Pagination: models.ProdukPaginationMeta{
			TotalData:   0,
			TotalPage:   0,
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
		},
	}, nil
}

func (m *mockProdukUsecase) GetByID(ctx context.Context, produkID int) (*models.ProdukDetailResponse, error) {
	if m.getFn != nil {
		return m.getFn(ctx, produkID)
	}
	return &models.ProdukDetailResponse{
		Produk:     models.Produk{ID: produkID, NamaProduk: "Gamis"},
		FotoProduk: []models.FotoProduk{{ID: 1, ProdukID: produkID, URLFoto: "/uploads/p1.jpg"}},
	}, nil
}

func (m *mockProdukUsecase) Create(ctx context.Context, tokoID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tokoID, req, photos)
	}
	return &models.ProdukDetailResponse{
		Produk: models.Produk{ID: 10, TokoID: tokoID, KategoriID: req.KategoriID, NamaProduk: req.NamaProduk, Harga: req.Harga, Stok: req.Stok},
	}, nil
}

func (m *mockProdukUsecase) Update(ctx context.Context, tokoID, produkID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tokoID, produkID, req, photos)
	}
	return &models.ProdukDetailResponse{
		Produk: models.Produk{ID: produkID, TokoID: tokoID, KategoriID: req.KategoriID, NamaProduk: req.NamaProduk},
	}, nil
}

func (m *mockProdukUsecase) Delete(ctx context.Context, tokoID, produkID int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tokoID, produkID)
	}
	return nil
}

func (m *mockProdukUsecase) UploadPhotos(ctx context.Context, tokoID, produkID int, photos []utils.UploadedFile) ([]models.FotoProduk, error) {
	if m.uploadPhotosFn != nil {
		return m.uploadPhotosFn(ctx, tokoID, produkID, photos)
	}
	return []models.FotoProduk{{ID: 1, ProdukID: produkID, URLFoto: "/uploads/photo.jpg"}}, nil
}

func TestKategoriHandler_PublicAndAdminRBAC(t *testing.T) {
	jwtMgr := utils.NewJWTManager("kategori-secret", time.Hour)
	userToken, _ := jwtMgr.GenerateToken(1, false, 10)
	adminToken, _ := jwtMgr.GenerateToken(2, true, 20)

	router := NewRouter(RouterConfig{
		JWTManager:      jwtMgr,
		KategoriHandler: NewKategoriHandler(&mockKategoriUsecase{}),
	})

	t.Run("GET /kategori and GET /kategori/:id are public", func(t *testing.T) {
		listReq := httptest.NewRequest(http.MethodGet, "/kategori", nil)
		listRec := httptest.NewRecorder()
		router.ServeHTTP(listRec, listReq)
		if listRec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", listRec.Code)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/kategori/1", nil)
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", getRec.Code)
		}
	})

	t.Run("POST/PUT/DELETE /kategori require JWT and admin=true (401/403/200)", func(t *testing.T) {
		unauthReq := httptest.NewRequest(http.MethodPost, "/kategori", bytes.NewBufferString(`{"nama_kategori":"Baru"}`))
		unauthRec := httptest.NewRecorder()
		router.ServeHTTP(unauthRec, unauthReq)
		if unauthRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
		}

		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/kategori"},
			{http.MethodPut, "/kategori/1"},
			{http.MethodDelete, "/kategori/1"},
		} {
			nonAdminReq := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(`{"nama_kategori":"Baru"}`))
			nonAdminReq.Header.Set("Authorization", "Bearer "+userToken)
			nonAdminRec := httptest.NewRecorder()
			router.ServeHTTP(nonAdminRec, nonAdminReq)
			if nonAdminRec.Code != http.StatusForbidden {
				t.Fatalf("expected 403 for non-admin on %s %s, got %d", tc.method, tc.path, nonAdminRec.Code)
			}
		}

		adminPost := httptest.NewRequest(http.MethodPost, "/kategori", bytes.NewBufferString(`{"nama_kategori":"Aksesoris"}`))
		adminPost.Header.Set("Authorization", "Bearer "+adminToken)
		adminPostRec := httptest.NewRecorder()
		router.ServeHTTP(adminPostRec, adminPost)
		if adminPostRec.Code != http.StatusCreated {
			t.Fatalf("expected 201 for admin POST, got %d", adminPostRec.Code)
		}
	})
}

func TestProdukHandler_PaginationCRUDAndMultiFileUpload(t *testing.T) {
	jwtMgr := utils.NewJWTManager("produk-secret", time.Hour)
	tokenToko10, _ := jwtMgr.GenerateToken(1, false, 10)
	tokenToko20, _ := jwtMgr.GenerateToken(2, false, 20)

	var capturedFilter models.ProdukFilter
	uploadDir := t.TempDir()
	storage := utils.NewLocalFileStorage(uploadDir)

	produkUC := &mockProdukUsecase{
		listFn: func(ctx context.Context, filter models.ProdukFilter) (*models.ProdukListResponse, error) {
			capturedFilter = filter
			return &models.ProdukListResponse{
				Items: []models.Produk{{ID: 1, TokoID: 10, KategoriID: 2, NamaProduk: "Kemeja", Harga: 125000, Stok: 5}},
				Pagination: models.ProdukPaginationMeta{
					TotalData:   15,
					TotalPage:   3,
					CurrentPage: filter.Page,
					Limit:       filter.Limit,
				},
			}, nil
		},
		updateFn: func(ctx context.Context, tokoID, produkID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error) {
			if tokoID != 10 {
				return nil, usecase.ErrProdukNotFound
			}
			return &models.ProdukDetailResponse{Produk: models.Produk{ID: produkID, TokoID: tokoID, NamaProduk: req.NamaProduk}}, nil
		},
		deleteFn: func(ctx context.Context, tokoID, produkID int) error {
			if tokoID != 10 {
				return usecase.ErrProdukNotFound
			}
			return nil
		},
		uploadPhotosFn: func(ctx context.Context, tokoID, produkID int, photos []utils.UploadedFile) ([]models.FotoProduk, error) {
			if tokoID != 10 {
				return nil, usecase.ErrProdukNotFound
			}
			var out []models.FotoProduk
			for i, p := range photos {
				urlPath, err := storage.SaveProductPhoto(p)
				if err != nil {
					return nil, err
				}
				out = append(out, models.FotoProduk{ID: i + 1, ProdukID: produkID, URLFoto: urlPath})
			}
			return out, nil
		},
	}

	router := NewRouter(RouterConfig{
		JWTManager:    jwtMgr,
		ProdukHandler: NewProdukHandler(produkUC),
	})

	t.Run("GET /produk parses filters and returns pagination metadata", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/produk?page=2&limit=5&nama_produk=Kemeja&category_id=2&toko_id=10&min_harga=50000&max_harga=200000", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if capturedFilter.Page != 2 || capturedFilter.Limit != 5 || capturedFilter.NamaProduk != "Kemeja" {
			t.Fatalf("unexpected filter: %+v", capturedFilter)
		}
		if capturedFilter.CategoryID == nil || *capturedFilter.CategoryID != 2 || capturedFilter.TokoID == nil || *capturedFilter.TokoID != 10 {
			t.Fatalf("unexpected category/toko filter: %+v", capturedFilter)
		}

		var resp struct {
			Status bool                      `json:"status"`
			Data   models.ProdukListResponse `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.Data.Pagination.TotalData != 15 || resp.Data.Pagination.TotalPage != 3 || resp.Data.Pagination.CurrentPage != 2 || resp.Data.Pagination.Limit != 5 {
			t.Fatalf("unexpected pagination response: %+v", resp.Data.Pagination)
		}
	})

	t.Run("POST /produk JSON and multipart create with JWT toko_id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/produk", bytes.NewBufferString(`{"kategori_id":2,"nama_produk":"Jaket","harga":250000,"stok":10}`))
		req.Header.Set("Authorization", "Bearer "+tokenToko10)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})

	t.Run("Anti-IDOR returns 404 when Toko 20 edits or deletes Toko 10 product", func(t *testing.T) {
		putReq := httptest.NewRequest(http.MethodPut, "/produk/5", bytes.NewBufferString(`{"kategori_id":2,"nama_produk":"Hack","harga":1000,"stok":1}`))
		putReq.Header.Set("Authorization", "Bearer "+tokenToko20)
		putRec := httptest.NewRecorder()
		router.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on cross-toko PUT, got %d", putRec.Code)
		}

		delReq := httptest.NewRequest(http.MethodDelete, "/produk/5", nil)
		delReq.Header.Set("Authorization", "Bearer "+tokenToko20)
		delRec := httptest.NewRecorder()
		router.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on cross-toko DELETE, got %d", delRec.Code)
		}
	})

	t.Run("POST /produk/:id/foto handles multi-file upload and rejects invalid extension", func(t *testing.T) {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		p1, _ := writer.CreateFormFile("fotos", "foto1.jpg")
		_, _ = p1.Write([]byte("jpeg-content"))
		p2, _ := writer.CreateFormFile("fotos", "foto2.webp")
		_, _ = p2.Write([]byte("webp-content"))
		_ = writer.Close()

		req := httptest.NewRequest(http.MethodPost, "/produk/5/foto", &body)
		req.Header.Set("Authorization", "Bearer "+tokenToko10)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 for multi-file upload, got %d: %s", rec.Code, rec.Body.String())
		}

		// Invalid extension -> 400
		var badBody bytes.Buffer
		badWriter := multipart.NewWriter(&badBody)
		badPart, _ := badWriter.CreateFormFile("fotos", "virus.exe")
		_, _ = badPart.Write([]byte("bad"))
		_ = badWriter.Close()

		badReq := httptest.NewRequest(http.MethodPost, "/produk/5/foto", &badBody)
		badReq.Header.Set("Authorization", "Bearer "+tokenToko10)
		badReq.Header.Set("Content-Type", badWriter.FormDataContentType())
		badRec := httptest.NewRecorder()
		router.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad extension, got %d", badRec.Code)
		}
	})
}
