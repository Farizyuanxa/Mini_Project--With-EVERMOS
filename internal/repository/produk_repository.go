package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"evermos-api/internal/models"
)

// ProdukRepository defines persistence operations for produk and foto_produk tables.
// Mutation queries enforce store ownership via (id, toko_id) to prevent IDOR.
type ProdukRepository interface {
	List(ctx context.Context, filter models.ProdukFilter) ([]models.Produk, int64, error)
	FindByID(ctx context.Context, id int) (*models.Produk, error)
	FindByIDForUpdate(ctx context.Context, id int) (*models.Produk, error)
	FindByIDAndTokoID(ctx context.Context, id, tokoID int) (*models.Produk, error)
	Create(ctx context.Context, produk *models.Produk) error
	UpdateByIDAndTokoID(ctx context.Context, produk *models.Produk) error
	DeductStock(ctx context.Context, id, qty int) error
	DeleteByIDAndTokoID(ctx context.Context, id, tokoID int) error
	ListPhotosByProdukID(ctx context.Context, produkID int) ([]models.FotoProduk, error)
	CreatePhoto(ctx context.Context, foto *models.FotoProduk) error
}

// MySQLProdukRepository implements ProdukRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLProdukRepository struct {
	q DBTX
}

// NewMySQLProdukRepository constructs a MySQLProdukRepository.
func NewMySQLProdukRepository(q DBTX) ProdukRepository {
	return &MySQLProdukRepository{q: normalizeDBTX(q)}
}

// List returns paginated products matching filter along with the total matching row count.
func (r *MySQLProdukRepository) List(ctx context.Context, filter models.ProdukFilter) ([]models.Produk, int64, error) {
	if r.q == nil {
		return nil, 0, ErrDBNotConfigured
	}

	whereClause, args := buildProdukFilterClause(filter)

	var totalData int64
	countQuery := `SELECT COUNT(*) FROM produk` + whereClause
	if err := r.q.QueryRowContext(ctx, countQuery, args...).Scan(&totalData); err != nil {
		return nil, 0, fmt.Errorf("count produk: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := `
		SELECT id, toko_id, kategori_id, nama_produk, harga, stok, deskripsi, created_at, updated_at
		FROM produk` + whereClause + `
		ORDER BY id DESC
		LIMIT ? OFFSET ?`

	listArgs := make([]any, 0, len(args)+2)
	listArgs = append(listArgs, args...)
	listArgs = append(listArgs, filter.Limit, offset)

	rows, err := r.q.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list produk: %w", err)
	}
	defer rows.Close()

	items := []models.Produk{}
	for rows.Next() {
		p, err := scanProdukRow(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan produk row: %w", err)
		}
		items = append(items, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate produk rows: %w", err)
	}

	return items, totalData, nil
}

// FindByID retrieves a single product by ID.
func (r *MySQLProdukRepository) FindByID(ctx context.Context, id int) (*models.Produk, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, toko_id, kategori_id, nama_produk, harga, stok, deskripsi, created_at, updated_at
		FROM produk
		WHERE id = ?
		LIMIT 1`

	p, err := scanProdukRow(r.q.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find produk by id: %w", err)
	}
	return p, nil
}

// FindByIDForUpdate locks and retrieves a product row inside an active transaction.
func (r *MySQLProdukRepository) FindByIDForUpdate(ctx context.Context, id int) (*models.Produk, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, toko_id, kategori_id, nama_produk, harga, stok, deskripsi, created_at, updated_at
		FROM produk
		WHERE id = ?
		FOR UPDATE`

	p, err := scanProdukRow(r.q.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find produk for update: %w", err)
	}
	return p, nil
}

// FindByIDAndTokoID retrieves a single product strictly owned by tokoID.
func (r *MySQLProdukRepository) FindByIDAndTokoID(ctx context.Context, id, tokoID int) (*models.Produk, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, toko_id, kategori_id, nama_produk, harga, stok, deskripsi, created_at, updated_at
		FROM produk
		WHERE id = ? AND toko_id = ?
		LIMIT 1`

	p, err := scanProdukRow(r.q.QueryRowContext(ctx, query, id, tokoID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find produk by id and toko_id: %w", err)
	}
	return p, nil
}

// Create inserts a new product and populates produk.ID from LastInsertId.
func (r *MySQLProdukRepository) Create(ctx context.Context, produk *models.Produk) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		INSERT INTO produk (toko_id, kategori_id, nama_produk, harga, stok, deskripsi)
		VALUES (?, ?, ?, ?, ?, ?)`

	res, err := r.q.ExecContext(ctx, query, produk.TokoID, produk.KategoriID, produk.NamaProduk, produk.Harga, produk.Stok, produk.Deskripsi)
	if err != nil {
		return fmt.Errorf("insert produk: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted produk id: %w", err)
	}
	produk.ID = int(id)
	return nil
}

// UpdateByIDAndTokoID updates a product strictly matching id and toko_id.
func (r *MySQLProdukRepository) UpdateByIDAndTokoID(ctx context.Context, produk *models.Produk) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		UPDATE produk
		SET kategori_id = ?, nama_produk = ?, harga = ?, stok = ?, deskripsi = ?
		WHERE id = ? AND toko_id = ?`

	_, err := r.q.ExecContext(ctx, query, produk.KategoriID, produk.NamaProduk, produk.Harga, produk.Stok, produk.Deskripsi, produk.ID, produk.TokoID)
	if err != nil {
		return fmt.Errorf("update produk: %w", err)
	}
	return nil
}

// DeductStock atomically decrements product stock if sufficient quantity remains.
func (r *MySQLProdukRepository) DeductStock(ctx context.Context, id, qty int) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `UPDATE produk SET stok = stok - ? WHERE id = ? AND stok >= ?`
	res, err := r.q.ExecContext(ctx, query, qty, id, qty)
	if err != nil {
		return fmt.Errorf("deduct produk stock: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deducted stock rows: %w", err)
	}
	if rows == 0 {
		return ErrInsufficientStock
	}
	return nil
}

// DeleteByIDAndTokoID deletes a product strictly matching id and toko_id.
func (r *MySQLProdukRepository) DeleteByIDAndTokoID(ctx context.Context, id, tokoID int) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `DELETE FROM produk WHERE id = ? AND toko_id = ?`
	res, err := r.q.ExecContext(ctx, query, id, tokoID)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrForeignKeyConstraint) {
			return mapped
		}
		return fmt.Errorf("delete produk: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted produk rows: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// ListPhotosByProdukID retrieves all attached photos for a product.
func (r *MySQLProdukRepository) ListPhotosByProdukID(ctx context.Context, produkID int) ([]models.FotoProduk, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, produk_id, url_foto, created_at
		FROM foto_produk
		WHERE produk_id = ?
		ORDER BY id ASC`

	rows, err := r.q.QueryContext(ctx, query, produkID)
	if err != nil {
		return nil, fmt.Errorf("list foto_produk: %w", err)
	}
	defer rows.Close()

	photos := []models.FotoProduk{}
	for rows.Next() {
		var f models.FotoProduk
		if err := rows.Scan(&f.ID, &f.ProdukID, &f.URLFoto, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan foto_produk row: %w", err)
		}
		photos = append(photos, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate foto_produk rows: %w", err)
	}

	return photos, nil
}

// CreatePhoto inserts a foto_produk record and populates foto.ID from LastInsertId.
func (r *MySQLProdukRepository) CreatePhoto(ctx context.Context, foto *models.FotoProduk) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `INSERT INTO foto_produk (produk_id, url_foto) VALUES (?, ?)`
	res, err := r.q.ExecContext(ctx, query, foto.ProdukID, foto.URLFoto)
	if err != nil {
		return fmt.Errorf("insert foto_produk: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted foto_produk id: %w", err)
	}
	foto.ID = int(id)
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProdukRow(s rowScanner) (*models.Produk, error) {
	var (
		p         models.Produk
		deskripsi sql.NullString
	)
	err := s.Scan(
		&p.ID,
		&p.TokoID,
		&p.KategoriID,
		&p.NamaProduk,
		&p.Harga,
		&p.Stok,
		&deskripsi,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if deskripsi.Valid {
		val := deskripsi.String
		p.Deskripsi = &val
	}
	return &p, nil
}

func buildProdukFilterClause(filter models.ProdukFilter) (string, []any) {
	var (
		clauses []string
		args    []any
	)

	if name := strings.TrimSpace(filter.NamaProduk); name != "" {
		clauses = append(clauses, "nama_produk LIKE ?")
		args = append(args, "%"+name+"%")
	}
	if filter.CategoryID != nil {
		clauses = append(clauses, "kategori_id = ?")
		args = append(args, *filter.CategoryID)
	}
	if filter.TokoID != nil {
		clauses = append(clauses, "toko_id = ?")
		args = append(args, *filter.TokoID)
	}
	if filter.MinHarga != nil {
		clauses = append(clauses, "harga >= ?")
		args = append(args, *filter.MinHarga)
	}
	if filter.MaxHarga != nil {
		clauses = append(clauses, "harga <= ?")
		args = append(args, *filter.MaxHarga)
	}

	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
