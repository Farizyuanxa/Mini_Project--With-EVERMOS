package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"evermos-api/internal/models"
)

// KategoriRepository defines persistence operations for the kategori table.
type KategoriRepository interface {
	List(ctx context.Context) ([]models.Kategori, error)
	FindByID(ctx context.Context, id int) (*models.Kategori, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	ExistsByNameExcludingID(ctx context.Context, name string, excludeID int) (bool, error)
	Create(ctx context.Context, kategori *models.Kategori) error
	Update(ctx context.Context, kategori *models.Kategori) error
	Delete(ctx context.Context, id int) error
}

// MySQLKategoriRepository implements KategoriRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLKategoriRepository struct {
	q DBTX
}

// NewMySQLKategoriRepository constructs a MySQLKategoriRepository.
func NewMySQLKategoriRepository(q DBTX) KategoriRepository {
	return &MySQLKategoriRepository{q: normalizeDBTX(q)}
}

// List returns all categories ordered by ID ascending.
func (r *MySQLKategoriRepository) List(ctx context.Context) ([]models.Kategori, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, nama_kategori, created_at, updated_at
		FROM kategori
		ORDER BY id ASC`

	rows, err := r.q.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list kategori: %w", err)
	}
	defer rows.Close()

	list := []models.Kategori{}
	for rows.Next() {
		var k models.Kategori
		if err := rows.Scan(&k.ID, &k.NamaKategori, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan kategori row: %w", err)
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate kategori rows: %w", err)
	}

	return list, nil
}

// FindByID retrieves a single category by ID.
func (r *MySQLKategoriRepository) FindByID(ctx context.Context, id int) (*models.Kategori, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, nama_kategori, created_at, updated_at
		FROM kategori
		WHERE id = ?
		LIMIT 1`

	var k models.Kategori
	err := r.q.QueryRowContext(ctx, query, id).Scan(&k.ID, &k.NamaKategori, &k.CreatedAt, &k.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find kategori by id: %w", err)
	}

	return &k, nil
}

// ExistsByName returns true if a category with the given name already exists.
func (r *MySQLKategoriRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM kategori WHERE nama_kategori = ?)`, name).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check kategori existence: %w", err)
	}
	return exists, nil
}

// ExistsByNameExcludingID returns true if another category already has the given name.
func (r *MySQLKategoriRepository) ExistsByNameExcludingID(ctx context.Context, name string, excludeID int) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM kategori WHERE nama_kategori = ? AND id <> ?)`, name, excludeID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check kategori existence excluding id: %w", err)
	}
	return exists, nil
}

// Create inserts a new category and populates kategori.ID.
func (r *MySQLKategoriRepository) Create(ctx context.Context, kategori *models.Kategori) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `INSERT INTO kategori (nama_kategori) VALUES (?)`
	res, err := r.q.ExecContext(ctx, query, kategori.NamaKategori)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrDuplicateKategori) {
			return mapped
		}
		return fmt.Errorf("insert kategori: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted kategori id: %w", err)
	}
	kategori.ID = int(id)
	return nil
}

// Update updates nama_kategori for kategori.ID.
func (r *MySQLKategoriRepository) Update(ctx context.Context, kategori *models.Kategori) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `UPDATE kategori SET nama_kategori = ? WHERE id = ?`
	_, err := r.q.ExecContext(ctx, query, kategori.NamaKategori, kategori.ID)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrDuplicateKategori) {
			return mapped
		}
		return fmt.Errorf("update kategori: %w", err)
	}
	return nil
}

// Delete removes a category by ID.
func (r *MySQLKategoriRepository) Delete(ctx context.Context, id int) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `DELETE FROM kategori WHERE id = ?`
	res, err := r.q.ExecContext(ctx, query, id)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrForeignKeyConstraint) {
			return mapped
		}
		return fmt.Errorf("delete kategori: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted kategori rows: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
