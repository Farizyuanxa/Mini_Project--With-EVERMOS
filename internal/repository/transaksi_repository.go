package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"evermos-api/internal/models"
)

// TransaksiRepository defines persistence operations for log_produk, transaksi, and detail_transaksi.
// Single-record reads enforce ownership via (id, user_id) to prevent IDOR.
type TransaksiRepository interface {
	CreateLogProduk(ctx context.Context, logProduk *models.LogProduk) error
	CreateTransaksi(ctx context.Context, transaksi *models.Transaksi) error
	CreateDetailTransaksi(ctx context.Context, detail *models.DetailTransaksi) error
	ListByUserID(ctx context.Context, userID int) ([]models.Transaksi, error)
	FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Transaksi, error)
	ListDetailsByTransaksiID(ctx context.Context, transaksiID int) ([]models.DetailTransaksiItemResponse, error)
}

// MySQLTransaksiRepository implements TransaksiRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLTransaksiRepository struct {
	q DBTX
}

// NewMySQLTransaksiRepository constructs a MySQLTransaksiRepository.
func NewMySQLTransaksiRepository(q DBTX) TransaksiRepository {
	return &MySQLTransaksiRepository{q: normalizeDBTX(q)}
}

// CreateLogProduk inserts an immutable product snapshot into log_produk and populates logProduk.ID.
func (r *MySQLTransaksiRepository) CreateLogProduk(ctx context.Context, logProduk *models.LogProduk) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		INSERT INTO log_produk (produk_id, toko_id, kategori_id, nama_produk, harga, deskripsi)
		VALUES (?, ?, ?, ?, ?, ?)`

	res, err := r.q.ExecContext(
		ctx,
		query,
		logProduk.ProdukID,
		logProduk.TokoID,
		logProduk.KategoriID,
		logProduk.NamaProduk,
		logProduk.Harga,
		logProduk.Deskripsi,
	)
	if err != nil {
		return fmt.Errorf("insert log_produk: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted log_produk id: %w", err)
	}
	logProduk.ID = int(id)
	return nil
}

// CreateTransaksi inserts a transaction header row and populates transaksi.ID.
func (r *MySQLTransaksiRepository) CreateTransaksi(ctx context.Context, transaksi *models.Transaksi) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		INSERT INTO transaksi (user_id, alamat_id, total_harga, harga_doku, kode_invoice)
		VALUES (?, ?, ?, ?, ?)`

	res, err := r.q.ExecContext(
		ctx,
		query,
		transaksi.UserID,
		transaksi.AlamatID,
		transaksi.TotalHarga,
		transaksi.HargaDoku,
		transaksi.KodeInvoice,
	)
	if err != nil {
		return fmt.Errorf("insert transaksi: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted transaksi id: %w", err)
	}
	transaksi.ID = int(id)
	return nil
}

// CreateDetailTransaksi inserts a transaction line item row and populates detail.ID.
func (r *MySQLTransaksiRepository) CreateDetailTransaksi(ctx context.Context, detail *models.DetailTransaksi) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		INSERT INTO detail_transaksi (transaksi_id, log_produk_id, toko_id, kuantitas, harga_total)
		VALUES (?, ?, ?, ?, ?)`

	res, err := r.q.ExecContext(
		ctx,
		query,
		detail.TransaksiID,
		detail.LogProdukID,
		detail.TokoID,
		detail.Kuantitas,
		detail.HargaTotal,
	)
	if err != nil {
		return fmt.Errorf("insert detail_transaksi: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted detail_transaksi id: %w", err)
	}
	detail.ID = int(id)
	return nil
}

// ListByUserID returns all transactions owned by userID ordered newest first.
func (r *MySQLTransaksiRepository) ListByUserID(ctx context.Context, userID int) ([]models.Transaksi, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, user_id, alamat_id, total_harga, harga_doku, kode_invoice, created_at
		FROM transaksi
		WHERE user_id = ?
		ORDER BY id DESC`

	rows, err := r.q.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list transaksi by user_id: %w", err)
	}
	defer rows.Close()

	items := []models.Transaksi{}
	for rows.Next() {
		var t models.Transaksi
		if err := rows.Scan(
			&t.ID,
			&t.UserID,
			&t.AlamatID,
			&t.TotalHarga,
			&t.HargaDoku,
			&t.KodeInvoice,
			&t.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan transaksi row: %w", err)
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transaksi rows: %w", err)
	}

	return items, nil
}

// FindByIDAndUserID retrieves a single transaction strictly owned by userID.
func (r *MySQLTransaksiRepository) FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Transaksi, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, user_id, alamat_id, total_harga, harga_doku, kode_invoice, created_at
		FROM transaksi
		WHERE id = ? AND user_id = ?
		LIMIT 1`

	var t models.Transaksi
	err := r.q.QueryRowContext(ctx, query, id, userID).Scan(
		&t.ID,
		&t.UserID,
		&t.AlamatID,
		&t.TotalHarga,
		&t.HargaDoku,
		&t.KodeInvoice,
		&t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find transaksi by id and user_id: %w", err)
	}

	return &t, nil
}

// ListDetailsByTransaksiID retrieves all line items and their snapshotted log_produk rows for transaksiID.
func (r *MySQLTransaksiRepository) ListDetailsByTransaksiID(ctx context.Context, transaksiID int) ([]models.DetailTransaksiItemResponse, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT
			dt.id, dt.transaksi_id, dt.log_produk_id, dt.toko_id, dt.kuantitas, dt.harga_total, dt.created_at,
			lp.id, lp.produk_id, lp.toko_id, lp.kategori_id, lp.nama_produk, lp.harga, lp.deskripsi, lp.created_at
		FROM detail_transaksi dt
		INNER JOIN log_produk lp ON lp.id = dt.log_produk_id
		WHERE dt.transaksi_id = ?
		ORDER BY dt.id ASC`

	rows, err := r.q.QueryContext(ctx, query, transaksiID)
	if err != nil {
		return nil, fmt.Errorf("list detail_transaksi: %w", err)
	}
	defer rows.Close()

	items := []models.DetailTransaksiItemResponse{}
	for rows.Next() {
		var (
			item      models.DetailTransaksiItemResponse
			deskripsi sql.NullString
		)
		if err := rows.Scan(
			&item.ID,
			&item.TransaksiID,
			&item.LogProdukID,
			&item.TokoID,
			&item.Kuantitas,
			&item.HargaTotal,
			&item.CreatedAt,
			&item.LogProduk.ID,
			&item.LogProduk.ProdukID,
			&item.LogProduk.TokoID,
			&item.LogProduk.KategoriID,
			&item.LogProduk.NamaProduk,
			&item.LogProduk.Harga,
			&deskripsi,
			&item.LogProduk.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan detail_transaksi row: %w", err)
		}
		if deskripsi.Valid {
			val := deskripsi.String
			item.LogProduk.Deskripsi = &val
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate detail_transaksi rows: %w", err)
	}

	return items, nil
}
