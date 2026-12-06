package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

type mockTransaksiUsecase struct {
	checkoutFn func(ctx context.Context, userID int, req models.CheckoutRequest) (*models.TransaksiDetailResponse, error)
	listFn     func(ctx context.Context, userID int) ([]models.Transaksi, error)
	getByIDFn  func(ctx context.Context, userID, transaksiID int) (*models.TransaksiDetailResponse, error)
}

func (m *mockTransaksiUsecase) Checkout(ctx context.Context, userID int, req models.CheckoutRequest) (*models.TransaksiDetailResponse, error) {
	if m.checkoutFn != nil {
		return m.checkoutFn(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockTransaksiUsecase) List(ctx context.Context, userID int) ([]models.Transaksi, error) {
	if m.listFn != nil {
		return m.listFn(ctx, userID)
	}
	return []models.Transaksi{}, nil
}

func (m *mockTransaksiUsecase) GetByID(ctx context.Context, userID, transaksiID int) (*models.TransaksiDetailResponse, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, userID, transaksiID)
	}
	return nil, usecase.ErrTransaksiNotFound
}

func TestTransaksiHandler_EndpointsAndAntiIDOR(t *testing.T) {
	jwtMgr := utils.NewJWTManager("transaksi-secret", time.Hour)
	tokenUser1, _ := jwtMgr.GenerateToken(1, false, 10)
	tokenUser2, _ := jwtMgr.GenerateToken(2, false, 20)

	uc := &mockTransaksiUsecase{
		checkoutFn: func(ctx context.Context, userID int, req models.CheckoutRequest) (*models.TransaksiDetailResponse, error) {
			if req.AlamatID == 999 {
				return nil, usecase.ErrAlamatNotFound
			}
			if len(req.Items) > 0 && req.Items[0].Kuantitas > 10 {
				return nil, usecase.ErrInsufficientStock
			}
			return &models.TransaksiDetailResponse{
				Transaksi: models.Transaksi{
					ID:          1,
					UserID:      userID,
					AlamatID:    req.AlamatID,
					TotalHarga:  200000,
					HargaDoku:   200000,
					KodeInvoice: "INV-12345",
				},
				Items: []models.DetailTransaksiItemResponse{
					{
						DetailTransaksi: models.DetailTransaksi{ID: 1, TransaksiID: 1, LogProdukID: 5, TokoID: 10, Kuantitas: 2, HargaTotal: 200000},
						LogProduk:       models.LogProduk{ID: 5, ProdukID: 3, NamaProduk: "Baju Koko", Harga: 100000},
					},
				},
			}, nil
		},
		listFn: func(ctx context.Context, userID int) ([]models.Transaksi, error) {
			return []models.Transaksi{{ID: 1, UserID: userID, KodeInvoice: "INV-12345", TotalHarga: 200000}}, nil
		},
		getByIDFn: func(ctx context.Context, userID, transaksiID int) (*models.TransaksiDetailResponse, error) {
			if userID == 1 && transaksiID == 1 {
				return &models.TransaksiDetailResponse{
					Transaksi: models.Transaksi{ID: 1, UserID: 1, KodeInvoice: "INV-12345", TotalHarga: 200000},
					Items:     []models.DetailTransaksiItemResponse{},
				}, nil
			}
			return nil, usecase.ErrTransaksiNotFound
		},
	}

	router := NewRouter(RouterConfig{
		JWTManager:       jwtMgr,
		TransaksiHandler: NewTransaksiHandler(uc),
	})

	t.Run("all transaksi endpoints require JWT (401)", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/transaksi"},
			{http.MethodGet, "/transaksi"},
			{http.MethodGet, "/transaksi/1"},
		} {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 on %s %s, got %d", tc.method, tc.path, rec.Code)
			}
		}
	})

	t.Run("POST /transaksi returns 201 on valid checkout", func(t *testing.T) {
		body := `{"alamat_id":7,"items":[{"produk_id":3,"kuantitas":2}]}`
		req := httptest.NewRequest(http.MethodPost, "/transaksi", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+tokenUser1)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp struct {
			Status bool                           `json:"status"`
			Data   models.TransaksiDetailResponse `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.Data.KodeInvoice != "INV-12345" || len(resp.Data.Items) != 1 {
			t.Fatalf("unexpected response data: %+v", resp.Data)
		}
	})

	t.Run("POST /transaksi returns 400 on insufficient stock and 404 on unowned alamat", func(t *testing.T) {
		stockReq := httptest.NewRequest(http.MethodPost, "/transaksi", bytes.NewBufferString(`{"alamat_id":7,"items":[{"produk_id":3,"kuantitas":99}]}`))
		stockReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		stockRec := httptest.NewRecorder()
		router.ServeHTTP(stockRec, stockReq)
		if stockRec.Code != http.StatusBadRequest || !strings.Contains(stockRec.Body.String(), "Stok tidak mencukupi") {
			t.Fatalf("expected 400 with 'Stok tidak mencukupi', got %d: %s", stockRec.Code, stockRec.Body.String())
		}

		addrReq := httptest.NewRequest(http.MethodPost, "/transaksi", bytes.NewBufferString(`{"alamat_id":999,"items":[{"produk_id":3,"kuantitas":1}]}`))
		addrReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		addrRec := httptest.NewRecorder()
		router.ServeHTTP(addrRec, addrReq)
		if addrRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for unowned alamat, got %d", addrRec.Code)
		}
	})

	t.Run("GET /transaksi and GET /transaksi/:id enforce Anti-IDOR", func(t *testing.T) {
		listReq := httptest.NewRequest(http.MethodGet, "/transaksi", nil)
		listReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		listRec := httptest.NewRecorder()
		router.ServeHTTP(listRec, listReq)
		if listRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on list, got %d", listRec.Code)
		}

		ownerReq := httptest.NewRequest(http.MethodGet, "/transaksi/1", nil)
		ownerReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		ownerRec := httptest.NewRecorder()
		router.ServeHTTP(ownerRec, ownerReq)
		if ownerRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for owner detail, got %d", ownerRec.Code)
		}

		otherReq := httptest.NewRequest(http.MethodGet, "/transaksi/1", nil)
		otherReq.Header.Set("Authorization", "Bearer "+tokenUser2)
		otherRec := httptest.NewRecorder()
		router.ServeHTTP(otherRec, otherReq)
		if otherRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for cross-user detail (Anti-IDOR), got %d", otherRec.Code)
		}

		badIDReq := httptest.NewRequest(http.MethodGet, "/transaksi/abc", nil)
		badIDReq.Header.Set("Authorization", "Bearer "+tokenUser1)
		badIDRec := httptest.NewRecorder()
		router.ServeHTTP(badIDRec, badIDReq)
		if badIDRec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid id, got %d", badIDRec.Code)
		}
	})
}
