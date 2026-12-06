package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

type mockTransaksiRepo struct {
	createLogProdukFn func(ctx context.Context, logProduk *models.LogProduk) error
	createTxFn        func(ctx context.Context, transaksi *models.Transaksi) error
	createDetailFn    func(ctx context.Context, detail *models.DetailTransaksi) error
	listByUserIDFn    func(ctx context.Context, userID int) ([]models.Transaksi, error)
	findByIDAndUserFn func(ctx context.Context, id, userID int) (*models.Transaksi, error)
	listDetailsFn     func(ctx context.Context, transaksiID int) ([]models.DetailTransaksiItemResponse, error)
}

func (m *mockTransaksiRepo) CreateLogProduk(ctx context.Context, logProduk *models.LogProduk) error {
	if m.createLogProdukFn != nil {
		return m.createLogProdukFn(ctx, logProduk)
	}
	return nil
}

func (m *mockTransaksiRepo) CreateTransaksi(ctx context.Context, transaksi *models.Transaksi) error {
	if m.createTxFn != nil {
		return m.createTxFn(ctx, transaksi)
	}
	return nil
}

func (m *mockTransaksiRepo) CreateDetailTransaksi(ctx context.Context, detail *models.DetailTransaksi) error {
	if m.createDetailFn != nil {
		return m.createDetailFn(ctx, detail)
	}
	return nil
}

func (m *mockTransaksiRepo) ListByUserID(ctx context.Context, userID int) ([]models.Transaksi, error) {
	if m.listByUserIDFn != nil {
		return m.listByUserIDFn(ctx, userID)
	}
	return []models.Transaksi{}, nil
}

func (m *mockTransaksiRepo) FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Transaksi, error) {
	if m.findByIDAndUserFn != nil {
		return m.findByIDAndUserFn(ctx, id, userID)
	}
	return nil, repository.ErrNotFound
}

func (m *mockTransaksiRepo) ListDetailsByTransaksiID(ctx context.Context, transaksiID int) ([]models.DetailTransaksiItemResponse, error) {
	if m.listDetailsFn != nil {
		return m.listDetailsFn(ctx, transaksiID)
	}
	return []models.DetailTransaksiItemResponse{}, nil
}

func TestTransaksiUsecase_Checkout(t *testing.T) {
	desc := "Bahan katun"

	t.Run("success creates log_produk snapshots, deducts stock, creates transaksi & details, and commits", func(t *testing.T) {
		stokMap := map[int]int{1: 10, 2: 5}
		produkMap := map[int]models.Produk{
			1: {ID: 1, TokoID: 10, KategoriID: 3, NamaProduk: "Kemeja", Harga: 100000, Stok: 10, Deskripsi: &desc},
			2: {ID: 2, TokoID: 20, KategoriID: 4, NamaProduk: "Celana", Harga: 150000, Stok: 5},
		}

		nextLogID := 0
		nextDetailID := 0
		var createdLogs []models.LogProduk
		var createdDetails []models.DetailTransaksi

		alamatRepo := &mockAlamatRepo{
			findFn: func(ctx context.Context, id, userID int) (*models.Alamat, error) {
				if id == 7 && userID == 1 {
					return &models.Alamat{ID: 7, UserID: 1}, nil
				}
				return nil, repository.ErrNotFound
			},
		}
		produkRepo := &mockProdukRepo{
			findByIDForUpdateFn: func(ctx context.Context, id int) (*models.Produk, error) {
				p, ok := produkMap[id]
				if !ok {
					return nil, repository.ErrNotFound
				}
				p.Stok = stokMap[id]
				return &p, nil
			},
			deductStockFn: func(ctx context.Context, id, qty int) error {
				if stokMap[id] < qty {
					return repository.ErrInsufficientStock
				}
				stokMap[id] -= qty
				return nil
			},
		}
		txRepo := &mockTransaksiRepo{
			createLogProdukFn: func(ctx context.Context, lp *models.LogProduk) error {
				nextLogID++
				lp.ID = nextLogID
				createdLogs = append(createdLogs, *lp)
				return nil
			},
			createTxFn: func(ctx context.Context, tr *models.Transaksi) error {
				tr.ID = 99
				return nil
			},
			createDetailFn: func(ctx context.Context, d *models.DetailTransaksi) error {
				nextDetailID++
				d.ID = nextDetailID
				createdDetails = append(createdDetails, *d)
				return nil
			},
		}

		txMgr := &mockTransactor{
			repos: repository.TxRepos{
				Alamat:    alamatRepo,
				Produk:    produkRepo,
				Transaksi: txRepo,
			},
		}

		uc := NewTransaksiUsecase(txRepo, txMgr)
		res, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{
			AlamatID: 7,
			Items: []models.TransaksiItemRequest{
				{ProdukID: 1, Kuantitas: 2},
				{ProdukID: 2, Kuantitas: 3},
			},
		})
		if err != nil {
			t.Fatalf("Checkout failed: %v", err)
		}

		if !txMgr.committed || txMgr.rolledBack {
			t.Fatalf("expected commit without rollback, got committed=%v rolledBack=%v", txMgr.committed, txMgr.rolledBack)
		}
		if res.ID != 99 || res.TotalHarga != 650000 || !strings.HasPrefix(res.KodeInvoice, "INV-") {
			t.Fatalf("unexpected transaksi header: %+v", res.Transaksi)
		}
		if stokMap[1] != 8 || stokMap[2] != 2 {
			t.Fatalf("unexpected remaining stock: %+v", stokMap)
		}
		if len(createdLogs) != 2 || len(createdDetails) != 2 || len(res.Items) != 2 {
			t.Fatalf("expected 2 log_produk and 2 detail_transaksi rows, got logs=%d details=%d items=%d", len(createdLogs), len(createdDetails), len(res.Items))
		}
		if createdDetails[0].LogProdukID != 1 || createdDetails[1].LogProdukID != 2 {
			t.Fatalf("expected detail_transaksi linked to log_produk IDs, got %+v", createdDetails)
		}
	})

	t.Run("insufficient stock returns ErrInsufficientStock and rolls back", func(t *testing.T) {
		alamatRepo := &mockAlamatRepo{
			findFn: func(ctx context.Context, id, userID int) (*models.Alamat, error) {
				return &models.Alamat{ID: id, UserID: userID}, nil
			},
		}
		produkRepo := &mockProdukRepo{
			findByIDForUpdateFn: func(ctx context.Context, id int) (*models.Produk, error) {
				return &models.Produk{ID: id, TokoID: 10, KategoriID: 1, NamaProduk: "Kemeja", Harga: 50000, Stok: 1}, nil
			},
		}
		txRepo := &mockTransaksiRepo{}
		txMgr := &mockTransactor{
			repos: repository.TxRepos{Alamat: alamatRepo, Produk: produkRepo, Transaksi: txRepo},
		}

		uc := NewTransaksiUsecase(txRepo, txMgr)
		_, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{
			AlamatID: 7,
			Items:    []models.TransaksiItemRequest{{ProdukID: 1, Kuantitas: 2}},
		})
		if !errors.Is(err, ErrInsufficientStock) || err.Error() != "Stok tidak mencukupi" {
			t.Fatalf("expected ErrInsufficientStock ('Stok tidak mencukupi'), got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback without commit, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("unowned alamat_id returns ErrAlamatNotFound and rolls back", func(t *testing.T) {
		txMgr := &mockTransactor{
			repos: repository.TxRepos{
				Alamat:    &mockAlamatRepo{},
				Produk:    &mockProdukRepo{},
				Transaksi: &mockTransaksiRepo{},
			},
		}
		uc := NewTransaksiUsecase(&mockTransaksiRepo{}, txMgr)

		_, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{
			AlamatID: 999,
			Items:    []models.TransaksiItemRequest{{ProdukID: 1, Kuantitas: 1}},
		})
		if !errors.Is(err, ErrAlamatNotFound) {
			t.Fatalf("expected ErrAlamatNotFound, got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("unknown produk_id returns ErrProdukNotFound and rolls back", func(t *testing.T) {
		txMgr := &mockTransactor{
			repos: repository.TxRepos{
				Alamat: &mockAlamatRepo{
					findFn: func(ctx context.Context, id, userID int) (*models.Alamat, error) {
						return &models.Alamat{ID: id, UserID: userID}, nil
					},
				},
				Produk:    &mockProdukRepo{},
				Transaksi: &mockTransaksiRepo{},
			},
		}
		uc := NewTransaksiUsecase(&mockTransaksiRepo{}, txMgr)

		_, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{
			AlamatID: 7,
			Items:    []models.TransaksiItemRequest{{ProdukID: 404, Kuantitas: 1}},
		})
		if !errors.Is(err, ErrProdukNotFound) {
			t.Fatalf("expected ErrProdukNotFound, got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("detail_transaksi failure rolls back entire transaction", func(t *testing.T) {
		detailErr := errors.New("detail insert error")
		txMgr := &mockTransactor{
			repos: repository.TxRepos{
				Alamat: &mockAlamatRepo{
					findFn: func(ctx context.Context, id, userID int) (*models.Alamat, error) {
						return &models.Alamat{ID: id, UserID: userID}, nil
					},
				},
				Produk: &mockProdukRepo{
					findByIDForUpdateFn: func(ctx context.Context, id int) (*models.Produk, error) {
						return &models.Produk{ID: id, TokoID: 10, KategoriID: 1, NamaProduk: "Item", Harga: 50000, Stok: 5}, nil
					},
				},
				Transaksi: &mockTransaksiRepo{
					createDetailFn: func(ctx context.Context, detail *models.DetailTransaksi) error {
						return detailErr
					},
				},
			},
		}
		uc := NewTransaksiUsecase(&mockTransaksiRepo{}, txMgr)

		_, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{
			AlamatID: 7,
			Items:    []models.TransaksiItemRequest{{ProdukID: 1, Kuantitas: 1}},
		})
		if !errors.Is(err, detailErr) {
			t.Fatalf("expected detailErr, got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("validation errors reject invalid checkout payload", func(t *testing.T) {
		uc := NewTransaksiUsecase(&mockTransaksiRepo{}, &mockTransactor{})
		_, err := uc.Checkout(context.Background(), 1, models.CheckoutRequest{})
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
	})
}

func TestTransaksiUsecase_ListAndGetByID_AntiIDOR(t *testing.T) {
	repo := &mockTransaksiRepo{
		listByUserIDFn: func(ctx context.Context, userID int) ([]models.Transaksi, error) {
			return []models.Transaksi{{ID: 10, UserID: userID, KodeInvoice: "INV-1"}}, nil
		},
		findByIDAndUserFn: func(ctx context.Context, id, userID int) (*models.Transaksi, error) {
			if id == 10 && userID == 1 {
				return &models.Transaksi{ID: 10, UserID: 1, KodeInvoice: "INV-1"}, nil
			}
			return nil, repository.ErrNotFound
		},
		listDetailsFn: func(ctx context.Context, transaksiID int) ([]models.DetailTransaksiItemResponse, error) {
			return []models.DetailTransaksiItemResponse{{
				DetailTransaksi: models.DetailTransaksi{ID: 1, TransaksiID: transaksiID, Kuantitas: 2},
				LogProduk:       models.LogProduk{ID: 5, NamaProduk: "Kemeja"},
			}}, nil
		},
	}

	uc := NewTransaksiUsecase(repo, &mockTransactor{})

	list, err := uc.List(context.Background(), 1)
	if err != nil || len(list) != 1 {
		t.Fatalf("List failed: len=%d err=%v", len(list), err)
	}

	detail, err := uc.GetByID(context.Background(), 1, 10)
	if err != nil || detail.ID != 10 || len(detail.Items) != 1 {
		t.Fatalf("GetByID failed: detail=%+v err=%v", detail, err)
	}

	if _, err := uc.GetByID(context.Background(), 2, 10); !errors.Is(err, ErrTransaksiNotFound) {
		t.Fatalf("expected ErrTransaksiNotFound for non-owner, got %v", err)
	}
}
