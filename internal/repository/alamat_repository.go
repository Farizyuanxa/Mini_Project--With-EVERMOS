package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"evermos-api/internal/models"
)

// AlamatRepository defines persistence operations for the alamat table.
// Single-record operations enforce ownership via (id, user_id) to prevent IDOR.
type AlamatRepository interface {
	ListByUserID(ctx context.Context, userID int) ([]models.Alamat, error)
	FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Alamat, error)
	Create(ctx context.Context, alamat *models.Alamat) error
	UpdateByIDAndUserID(ctx context.Context, alamat *models.Alamat) error
	DeleteByIDAndUserID(ctx context.Context, id, userID int) error
}

// MySQLAlamatRepository implements AlamatRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLAlamatRepository struct {
	q DBTX
}

// NewMySQLAlamatRepository constructs a MySQLAlamatRepository.
func NewMySQLAlamatRepository(q DBTX) AlamatRepository {
	return &MySQLAlamatRepository{q: normalizeDBTX(q)}
}

// ListByUserID returns all shipping addresses owned by userID.
func (r *MySQLAlamatRepository) ListByUserID(ctx context.Context, userID int) ([]models.Alamat, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, user_id, judul_alamat, nama_penerima, no_telp_penerima, detail_alamat,
		       id_provinsi, nama_provinsi, id_kota, nama_kota, created_at, updated_at
		FROM alamat
		WHERE user_id = ?
		ORDER BY id DESC`

	rows, err := r.q.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list alamat by user_id: %w", err)
	}
	defer rows.Close()

	list := []models.Alamat{}
	for rows.Next() {
		var a models.Alamat
		if err := rows.Scan(
			&a.ID,
			&a.UserID,
			&a.JudulAlamat,
			&a.NamaPenerima,
			&a.NoTelpPenerima,
			&a.DetailAlamat,
			&a.IDProvinsi,
			&a.NamaProvinsi,
			&a.IDKota,
			&a.NamaKota,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alamat row: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate alamat rows: %w", err)
	}

	return list, nil
}

// FindByIDAndUserID retrieves a single address strictly owned by userID.
func (r *MySQLAlamatRepository) FindByIDAndUserID(ctx context.Context, id, userID int) (*models.Alamat, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, user_id, judul_alamat, nama_penerima, no_telp_penerima, detail_alamat,
		       id_provinsi, nama_provinsi, id_kota, nama_kota, created_at, updated_at
		FROM alamat
		WHERE id = ? AND user_id = ?
		LIMIT 1`

	var a models.Alamat
	err := r.q.QueryRowContext(ctx, query, id, userID).Scan(
		&a.ID,
		&a.UserID,
		&a.JudulAlamat,
		&a.NamaPenerima,
		&a.NoTelpPenerima,
		&a.DetailAlamat,
		&a.IDProvinsi,
		&a.NamaProvinsi,
		&a.IDKota,
		&a.NamaKota,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find alamat by id and user_id: %w", err)
	}

	return &a, nil
}

// Create inserts a new alamat row and populates alamat.ID from LastInsertId.
func (r *MySQLAlamatRepository) Create(ctx context.Context, alamat *models.Alamat) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		INSERT INTO alamat (
			user_id, judul_alamat, nama_penerima, no_telp_penerima, detail_alamat,
			id_provinsi, nama_provinsi, id_kota, nama_kota
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := r.q.ExecContext(
		ctx,
		query,
		alamat.UserID,
		alamat.JudulAlamat,
		alamat.NamaPenerima,
		alamat.NoTelpPenerima,
		alamat.DetailAlamat,
		alamat.IDProvinsi,
		alamat.NamaProvinsi,
		alamat.IDKota,
		alamat.NamaKota,
	)
	if err != nil {
		return fmt.Errorf("insert alamat: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted alamat id: %w", err)
	}
	alamat.ID = int(id)
	return nil
}

// UpdateByIDAndUserID updates an existing alamat row strictly matching id and user_id.
func (r *MySQLAlamatRepository) UpdateByIDAndUserID(ctx context.Context, alamat *models.Alamat) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `
		UPDATE alamat
		SET judul_alamat = ?, nama_penerima = ?, no_telp_penerima = ?, detail_alamat = ?,
		    id_provinsi = ?, nama_provinsi = ?, id_kota = ?, nama_kota = ?
		WHERE id = ? AND user_id = ?`

	_, err := r.q.ExecContext(
		ctx,
		query,
		alamat.JudulAlamat,
		alamat.NamaPenerima,
		alamat.NoTelpPenerima,
		alamat.DetailAlamat,
		alamat.IDProvinsi,
		alamat.NamaProvinsi,
		alamat.IDKota,
		alamat.NamaKota,
		alamat.ID,
		alamat.UserID,
	)
	if err != nil {
		return fmt.Errorf("update alamat: %w", err)
	}
	return nil
}

// DeleteByIDAndUserID removes an alamat row strictly matching id and user_id.
func (r *MySQLAlamatRepository) DeleteByIDAndUserID(ctx context.Context, id, userID int) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `DELETE FROM alamat WHERE id = ? AND user_id = ?`
	res, err := r.q.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete alamat: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted alamat rows: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
