package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/emsifa"
	"evermos-api/pkg/utils"
)

type mockUserUsecase struct {
	getProfileFn    func(ctx context.Context, userID int) (*models.UserProfileResponse, error)
	updateProfileFn func(ctx context.Context, userID int, req models.UpdateProfileRequest) (*models.UserProfileResponse, error)
}

func (m *mockUserUsecase) GetProfile(ctx context.Context, userID int) (*models.UserProfileResponse, error) {
	if m.getProfileFn != nil {
		return m.getProfileFn(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserUsecase) UpdateProfile(ctx context.Context, userID int, req models.UpdateProfileRequest) (*models.UserProfileResponse, error) {
	if m.updateProfileFn != nil {
		return m.updateProfileFn(ctx, userID, req)
	}
	return nil, nil
}

type mockAlamatUsecase struct {
	listFn   func(ctx context.Context, userID int) ([]models.Alamat, error)
	getFn    func(ctx context.Context, userID, alamatID int) (*models.Alamat, error)
	createFn func(ctx context.Context, userID int, req models.AlamatRequest) (*models.Alamat, error)
	updateFn func(ctx context.Context, userID, alamatID int, req models.AlamatRequest) (*models.Alamat, error)
	deleteFn func(ctx context.Context, userID, alamatID int) error
}

func (m *mockAlamatUsecase) List(ctx context.Context, userID int) ([]models.Alamat, error) {
	if m.listFn != nil {
		return m.listFn(ctx, userID)
	}
	return []models.Alamat{}, nil
}

func (m *mockAlamatUsecase) GetByID(ctx context.Context, userID, alamatID int) (*models.Alamat, error) {
	if m.getFn != nil {
		return m.getFn(ctx, userID, alamatID)
	}
	return nil, nil
}

func (m *mockAlamatUsecase) Create(ctx context.Context, userID int, req models.AlamatRequest) (*models.Alamat, error) {
	if m.createFn != nil {
		return m.createFn(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockAlamatUsecase) Update(ctx context.Context, userID, alamatID int, req models.AlamatRequest) (*models.Alamat, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, userID, alamatID, req)
	}
	return nil, nil
}

func (m *mockAlamatUsecase) Delete(ctx context.Context, userID, alamatID int) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, userID, alamatID)
	}
	return nil
}

type mockWilayahClient struct {
	getProvincesFn func(ctx context.Context) ([]emsifa.Province, error)
	getRegenciesFn func(ctx context.Context, provinceID string) ([]emsifa.Regency, error)
}

func (m *mockWilayahClient) GetProvinces(ctx context.Context) ([]emsifa.Province, error) {
	if m.getProvincesFn != nil {
		return m.getProvincesFn(ctx)
	}
	return []emsifa.Province{{ID: "31", Name: "DKI JAKARTA"}}, nil
}

func (m *mockWilayahClient) GetRegencies(ctx context.Context, provinceID string) ([]emsifa.Regency, error) {
	if m.getRegenciesFn != nil {
		return m.getRegenciesFn(ctx, provinceID)
	}
	return []emsifa.Regency{{ID: "3171", ProvinceID: "31", Name: "KOTA JAKARTA SELATAN"}}, nil
}

func (m *mockWilayahClient) ValidateProvinceAndRegency(ctx context.Context, provinceID, regencyID string) (string, string, error) {
	return "DKI JAKARTA", "KOTA JAKARTA SELATAN", nil
}

func TestUserAndWilayahHandlers(t *testing.T) {
	jwtMgr := utils.NewJWTManager("handler-test-secret", time.Hour)
	tokenUser1, _ := jwtMgr.GenerateToken(1, false, 10)

	userUC := &mockUserUsecase{
		getProfileFn: func(ctx context.Context, userID int) (*models.UserProfileResponse, error) {
			return &models.UserProfileResponse{
				User: models.User{ID: userID, Nama: "Andi", Email: "andi@example.com"},
				Toko: &models.Toko{ID: 10, UserID: userID, NamaToko: "Toko Andi"},
			}, nil
		},
		updateProfileFn: func(ctx context.Context, userID int, req models.UpdateProfileRequest) (*models.UserProfileResponse, error) {
			if req.Email == "dup@example.com" {
				return nil, usecase.ErrEmailAlreadyExists
			}
			return &models.UserProfileResponse{
				User: models.User{ID: userID, Nama: req.Nama, Email: req.Email, NoTelp: req.NoTelp},
				Toko: &models.Toko{ID: 10, UserID: userID, NamaToko: "Toko Andi"},
			}, nil
		},
	}

	wilayahClient := &mockWilayahClient{
		getRegenciesFn: func(ctx context.Context, provinceID string) ([]emsifa.Regency, error) {
			if provinceID == "99" {
				return nil, emsifa.ErrProvinceNotFound
			}
			return []emsifa.Regency{{ID: "3171", ProvinceID: "31", Name: "KOTA JAKARTA SELATAN"}}, nil
		},
	}

	router := NewRouter(RouterConfig{
		JWTManager:     jwtMgr,
		UserHandler:    NewUserHandler(userUC),
		WilayahHandler: NewWilayahHandler(wilayahClient),
	})

	t.Run("GET /user/profile requires JWT", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("GET /user/profile returns user and toko", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
		req.Header.Set("Authorization", "Bearer "+tokenUser1)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("PUT /user/profile updates profile and returns 409 on conflict", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/user/profile", bytes.NewBufferString(`{"nama":"Andi Baru","email":"baru@example.com","no_telp":"081234567890"}`))
		req.Header.Set("Authorization", "Bearer "+tokenUser1)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		dupReq := httptest.NewRequest(http.MethodPut, "/user/profile", bytes.NewBufferString(`{"email":"dup@example.com"}`))
		dupReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		dupRec := httptest.NewRecorder()
		router.ServeHTTP(dupRec, dupReq)
		if dupRec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", dupRec.Code)
		}
	})

	t.Run("GET /wilayah/provinsi and /wilayah/kota/:provinsi_id", func(t *testing.T) {
		provReq := httptest.NewRequest(http.MethodGet, "/wilayah/provinsi", nil)
		provRec := httptest.NewRecorder()
		router.ServeHTTP(provRec, provReq)
		if provRec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", provRec.Code)
		}

		regReq := httptest.NewRequest(http.MethodGet, "/wilayah/kota/31", nil)
		regRec := httptest.NewRecorder()
		router.ServeHTTP(regRec, regReq)
		if regRec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", regRec.Code)
		}

		missingReq := httptest.NewRequest(http.MethodGet, "/wilayah/kota/99", nil)
		missingRec := httptest.NewRecorder()
		router.ServeHTTP(missingRec, missingReq)
		if missingRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", missingRec.Code)
		}
	})
}

func TestAlamatHandler_CRUDAndAntiIDOR(t *testing.T) {
	jwtMgr := utils.NewJWTManager("handler-test-secret", time.Hour)
	tokenUser1, _ := jwtMgr.GenerateToken(1, false, 10)
	tokenUser2, _ := jwtMgr.GenerateToken(2, false, 20)

	ownedAlamat := models.Alamat{
		ID:             5,
		UserID:         1,
		JudulAlamat:    "Rumah",
		NamaPenerima:   "Andi",
		NoTelpPenerima: "081234567890",
		DetailAlamat:   "Jl. Sudirman",
		IDProvinsi:     "31",
		NamaProvinsi:   "DKI JAKARTA",
		IDKota:         "3171",
		NamaKota:       "KOTA JAKARTA SELATAN",
	}

	alamatUC := &mockAlamatUsecase{
		listFn: func(ctx context.Context, userID int) ([]models.Alamat, error) {
			if userID == 1 {
				return []models.Alamat{ownedAlamat}, nil
			}
			return []models.Alamat{}, nil
		},
		getFn: func(ctx context.Context, userID, alamatID int) (*models.Alamat, error) {
			if userID == 1 && alamatID == 5 {
				copyA := ownedAlamat
				return &copyA, nil
			}
			return nil, usecase.ErrAlamatNotFound
		},
		createFn: func(ctx context.Context, userID int, req models.AlamatRequest) (*models.Alamat, error) {
			copyA := ownedAlamat
			copyA.UserID = userID
			return &copyA, nil
		},
		updateFn: func(ctx context.Context, userID, alamatID int, req models.AlamatRequest) (*models.Alamat, error) {
			if userID == 1 && alamatID == 5 {
				copyA := ownedAlamat
				copyA.JudulAlamat = req.JudulAlamat
				return &copyA, nil
			}
			return nil, usecase.ErrAlamatNotFound
		},
		deleteFn: func(ctx context.Context, userID, alamatID int) error {
			if userID == 1 && alamatID == 5 {
				return nil
			}
			return usecase.ErrAlamatNotFound
		},
	}

	router := NewRouter(RouterConfig{
		JWTManager:    jwtMgr,
		AlamatHandler: NewAlamatHandler(alamatUC),
	})

	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/alamat", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("POST /alamat creates alamat with 201", func(t *testing.T) {
		body := `{"judul_alamat":"Rumah","nama_penerima":"Andi","no_telp_penerima":"081234567890","detail_alamat":"Jl. Sudirman","id_provinsi":"31","id_kota":"3171"}`
		req := httptest.NewRequest(http.MethodPost, "/alamat", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+tokenUser1)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}

		var resp struct {
			Status bool          `json:"status"`
			Data   models.Alamat `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.Data.NamaProvinsi != "DKI JAKARTA" || resp.Data.NamaKota != "KOTA JAKARTA SELATAN" {
			t.Fatalf("expected EMSIFA names in response, got %+v", resp.Data)
		}
	})

	t.Run("Anti-IDOR: User 2 receives 404 on User 1 alamat GET/PUT/DELETE", func(t *testing.T) {
		getReq := httptest.NewRequest(http.MethodGet, "/alamat/5", nil)
		getReq.Header.Set("Authorization", "Bearer "+tokenUser2)
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on cross-user GET, got %d", getRec.Code)
		}

		putReq := httptest.NewRequest(http.MethodPut, "/alamat/5", bytes.NewBufferString(`{"judul_alamat":"Hack"}`))
		putReq.Header.Set("Authorization", "Bearer "+tokenUser2)
		putRec := httptest.NewRecorder()
		router.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on cross-user PUT, got %d", putRec.Code)
		}

		delReq := httptest.NewRequest(http.MethodDelete, "/alamat/5", nil)
		delReq.Header.Set("Authorization", "Bearer "+tokenUser2)
		delRec := httptest.NewRecorder()
		router.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on cross-user DELETE, got %d", delRec.Code)
		}
	})

	t.Run("invalid alamat id returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/alamat/abc", nil)
		req.Header.Set("Authorization", "Bearer "+tokenUser1)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("owner GET, LIST, PUT, DELETE succeed", func(t *testing.T) {
		listReq := httptest.NewRequest(http.MethodGet, "/alamat", nil)
		listReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		listRec := httptest.NewRecorder()
		router.ServeHTTP(listRec, listReq)
		if listRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on list, got %d", listRec.Code)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/alamat/5", nil)
		getReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on get, got %d", getRec.Code)
		}

		putReq := httptest.NewRequest(http.MethodPut, "/alamat/5", bytes.NewBufferString(`{"judul_alamat":"Kantor"}`))
		putReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		putRec := httptest.NewRecorder()
		router.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on put, got %d", putRec.Code)
		}

		delReq := httptest.NewRequest(http.MethodDelete, "/alamat/5", nil)
		delReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		delRec := httptest.NewRecorder()
		router.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on delete, got %d", delRec.Code)
		}
	})
}
