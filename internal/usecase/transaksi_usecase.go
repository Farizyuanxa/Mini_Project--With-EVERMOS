package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
)

var (
	// ErrTransaksiNotFound indicates the transaction does not exist or is not owned by the user.
	ErrTransaksiNotFound = errors.New("transaksi not found")
	// ErrInsufficientStock indicates requested item quantity exceeds available product stock.
	ErrInsufficientStock = errors.New("Stok tidak mencukupi")
)

// TransaksiUsecase defines checkout and order history operations.
type TransaksiUsecase interface {
	Checkout(ctx context.Context, userID int, req models.CheckoutRequest) (*models.TransaksiDetailResponse, error)
	List(ctx context.Context, userID int) ([]models.Transaksi, error)
	GetByID(ctx context.Context, userID, transaksiID int) (*models.TransaksiDetailResponse, error)
}

type transaksiUsecase struct {
	transaksiRepo repository.TransaksiRepository
	txManager     repository.Transactor
}

// NewTransaksiUsecase constructs a TransaksiUsecase.
func NewTransaksiUsecase(transaksiRepo repository.TransaksiRepository, txManager repository.Transactor) TransaksiUsecase {
	return &transaksiUsecase{
		transaksiRepo: transaksiRepo,
		txManager:     txManager,
	}
}

type stagedCheckoutItem struct {
	logProduk  *models.LogProduk
	tokoID     int
	kuantitas  int
	hargaTotal float64
}

// Checkout executes an atomic multi-table order creation inside a single DB transaction.
func (u *transaksiUsecase) Checkout(ctx context.Context, userID int, req models.CheckoutRequest) (*models.TransaksiDetailResponse, error) {
	if err := validateCheckoutRequest(req); err != nil {
		return nil, err
	}

	var (
		createdTx    *models.Transaksi
		createdItems []models.DetailTransaksiItemResponse
	)

	err := u.txManager.WithinTransaction(ctx, func(ctx context.Context, repos repository.TxRepos) error {
		if _, err := repos.Alamat.FindByIDAndUserID(ctx, req.AlamatID, userID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrAlamatNotFound
			}
			return fmt.Errorf("verify alamat ownership: %w", err)
		}

		var (
			totalHarga float64
			staged     = make([]stagedCheckoutItem, 0, len(req.Items))
		)

		for _, item := range req.Items {
			produk, err := repos.Produk.FindByIDForUpdate(ctx, item.ProdukID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return ErrProdukNotFound
				}
				return fmt.Errorf("lock produk %d: %w", item.ProdukID, err)
			}

			if produk.Stok < item.Kuantitas {
				return ErrInsufficientStock
			}

			if err := repos.Produk.DeductStock(ctx, produk.ID, item.Kuantitas); err != nil {
				if errors.Is(err, repository.ErrInsufficientStock) {
					return ErrInsufficientStock
				}
				return fmt.Errorf("deduct stock for produk %d: %w", produk.ID, err)
			}

			logProduk := &models.LogProduk{
				ProdukID:   produk.ID,
				TokoID:     produk.TokoID,
				KategoriID: produk.KategoriID,
				NamaProduk: produk.NamaProduk,
				Harga:      produk.Harga,
				Deskripsi:  produk.Deskripsi,
			}
			if err := repos.Transaksi.CreateLogProduk(ctx, logProduk); err != nil {
				return fmt.Errorf("snapshot log_produk: %w", err)
			}

			subtotal := produk.Harga * float64(item.Kuantitas)
			totalHarga += subtotal

			staged = append(staged, stagedCheckoutItem{
				logProduk:  logProduk,
				tokoID:     produk.TokoID,
				kuantitas:  item.Kuantitas,
				hargaTotal: subtotal,
			})
		}

		kodeInvoice, err := generateInvoiceCode()
		if err != nil {
			return err
		}

		txRecord := &models.Transaksi{
			UserID:      userID,
			AlamatID:    req.AlamatID,
			TotalHarga:  totalHarga,
			HargaDoku:   totalHarga,
			KodeInvoice: kodeInvoice,
		}
		if err := repos.Transaksi.CreateTransaksi(ctx, txRecord); err != nil {
			return fmt.Errorf("create transaksi: %w", err)
		}

		details := make([]models.DetailTransaksiItemResponse, 0, len(staged))
		for _, s := range staged {
			detail := &models.DetailTransaksi{
				TransaksiID: txRecord.ID,
				LogProdukID: s.logProduk.ID,
				TokoID:      s.tokoID,
				Kuantitas:   s.kuantitas,
				HargaTotal:  s.hargaTotal,
			}
			if err := repos.Transaksi.CreateDetailTransaksi(ctx, detail); err != nil {
				return fmt.Errorf("create detail_transaksi: %w", err)
			}

			details = append(details, models.DetailTransaksiItemResponse{
				DetailTransaksi: *detail,
				LogProduk:       *s.logProduk,
			})
		}

		createdTx = txRecord
		createdItems = details
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &models.TransaksiDetailResponse{
		Transaksi: *createdTx,
		Items:     createdItems,
	}, nil
}

// List returns all transactions owned by userID.
func (u *transaksiUsecase) List(ctx context.Context, userID int) ([]models.Transaksi, error) {
	items, err := u.transaksiRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list transaksi: %w", err)
	}
	return items, nil
}

// GetByID returns a single transaction and its line items strictly owned by userID.
func (u *transaksiUsecase) GetByID(ctx context.Context, userID, transaksiID int) (*models.TransaksiDetailResponse, error) {
	txRecord, err := u.transaksiRepo.FindByIDAndUserID(ctx, transaksiID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTransaksiNotFound
		}
		return nil, fmt.Errorf("get transaksi by id: %w", err)
	}

	items, err := u.transaksiRepo.ListDetailsByTransaksiID(ctx, txRecord.ID)
	if err != nil {
		return nil, fmt.Errorf("list transaksi details: %w", err)
	}

	return &models.TransaksiDetailResponse{
		Transaksi: *txRecord,
		Items:     items,
	}, nil
}

func validateCheckoutRequest(req models.CheckoutRequest) error {
	fields := make(map[string]string)
	if req.AlamatID <= 0 {
		fields["alamat_id"] = "alamat_id must be a positive integer"
	}
	if len(req.Items) == 0 {
		fields["items"] = "items must contain at least one product"
	}
	for i, item := range req.Items {
		if item.ProdukID <= 0 {
			fields[fmt.Sprintf("items[%d].produk_id", i)] = "produk_id must be a positive integer"
		}
		if item.Kuantitas <= 0 {
			fields[fmt.Sprintf("items[%d].kuantitas", i)] = "kuantitas must be greater than 0"
		}
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func generateInvoiceCode() (string, error) {
	var randBytes [4]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return "", fmt.Errorf("generate invoice code: %w", err)
	}
	return fmt.Sprintf("INV-%d-%s", time.Now().UTC().UnixNano(), hex.EncodeToString(randBytes[:])), nil
}
