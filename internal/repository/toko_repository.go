package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"evermos-api/internal/models"
)

// TokoRepository defines persistence operations for the toko table.
type TokoRepository interface {
	Create(ctx context.Context, toko *models.Toko) error
	FindByUserID(ctx context.Context, userID int) (*models.Toko, error)
}

// MySQLTokoRepository implements TokoRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLTokoRepository struct {
	q DBTX
}

// NewMySQLTokoRepository constructs a MySQLTokoRepository.
func NewMySQLTokoRepository(q DBTX) TokoRepository {
	return &MySQLTokoRepository{q: normalizeDBTX(q)}
}

// Create inserts a new toko row and populates toko.ID from LastInsertId.
func (r *MySQLTokoRepository) Create(ctx context.Context, toko *models.Toko) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `INSERT INTO toko (user_id, nama_toko, url_foto) VALUES (?, ?, ?)`
	res, err := r.q.ExecContext(ctx, query, toko.UserID, toko.NamaToko, toko.URLFoto)
	if err != nil {
		return fmt.Errorf("insert toko: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted toko id: %w", err)
	}
	toko.ID = int(id)
	return nil
}

// FindByUserID retrieves the store belonging to the specified user ID.
func (r *MySQLTokoRepository) FindByUserID(ctx context.Context, userID int) (*models.Toko, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, user_id, nama_toko, url_foto, created_at, updated_at
		FROM toko
		WHERE user_id = ?
		LIMIT 1`

	var (
		toko    models.Toko
		urlFoto sql.NullString
	)
	err := r.q.QueryRowContext(ctx, query, userID).Scan(
		&toko.ID,
		&toko.UserID,
		&toko.NamaToko,
		&urlFoto,
		&toko.CreatedAt,
		&toko.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find toko by user_id: %w", err)
	}

	if urlFoto.Valid {
		val := urlFoto.String
		toko.URLFoto = &val
	}

	return &toko, nil
}
