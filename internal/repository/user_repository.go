package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"evermos-api/internal/models"
)

// UserRepository defines persistence operations for the users table.
type UserRepository interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByNoTelp(ctx context.Context, noTelp string) (bool, error)
	ExistsByEmailExcludingID(ctx context.Context, email string, excludeID int) (bool, error)
	ExistsByNoTelpExcludingID(ctx context.Context, noTelp string, excludeID int) (bool, error)
	Create(ctx context.Context, user *models.User) error
	FindByEmailOrNoTelp(ctx context.Context, identifier string) (*models.User, error)
	FindByID(ctx context.Context, id int) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
}

// MySQLUserRepository implements UserRepository on top of DBTX (*sql.DB or *sql.Tx).
type MySQLUserRepository struct {
	q DBTX
}

// NewMySQLUserRepository constructs a MySQLUserRepository.
func NewMySQLUserRepository(q DBTX) UserRepository {
	return &MySQLUserRepository{q: normalizeDBTX(q)}
}

// ExistsByEmail returns true if a user with the given email already exists.
func (r *MySQLUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)`, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check email existence: %w", err)
	}
	return exists, nil
}

// ExistsByNoTelp returns true if a user with the given phone number already exists.
func (r *MySQLUserRepository) ExistsByNoTelp(ctx context.Context, noTelp string) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE no_telp = ?)`, noTelp).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check phone existence: %w", err)
	}
	return exists, nil
}

// Create inserts a new user row and populates user.ID from LastInsertId.
func (r *MySQLUserRepository) Create(ctx context.Context, user *models.User) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `INSERT INTO users (nama, email, no_telp, kata_sandi, is_admin) VALUES (?, ?, ?, ?, ?)`
	res, err := r.q.ExecContext(ctx, query, user.Nama, user.Email, user.NoTelp, user.KataSandi, user.IsAdmin)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrDuplicateEmail) || errors.Is(mapped, ErrDuplicateNoTelp) {
			return mapped
		}
		return fmt.Errorf("insert user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted user id: %w", err)
	}
	user.ID = int(id)
	return nil
}

// FindByEmailOrNoTelp retrieves a user matching either email or phone number.
func (r *MySQLUserRepository) FindByEmailOrNoTelp(ctx context.Context, identifier string) (*models.User, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, nama, email, no_telp, kata_sandi, is_admin, created_at, updated_at
		FROM users
		WHERE email = ? OR no_telp = ?
		LIMIT 1`

	var user models.User
	err := r.q.QueryRowContext(ctx, query, identifier, identifier).Scan(
		&user.ID,
		&user.Nama,
		&user.Email,
		&user.NoTelp,
		&user.KataSandi,
		&user.IsAdmin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user by identifier: %w", err)
	}

	return &user, nil
}

// ExistsByEmailExcludingID returns true if another user already uses the given email.
func (r *MySQLUserRepository) ExistsByEmailExcludingID(ctx context.Context, email string, excludeID int) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = ? AND id <> ?)`, email, excludeID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check email existence excluding id: %w", err)
	}
	return exists, nil
}

// ExistsByNoTelpExcludingID returns true if another user already uses the given phone number.
func (r *MySQLUserRepository) ExistsByNoTelpExcludingID(ctx context.Context, noTelp string, excludeID int) (bool, error) {
	if r.q == nil {
		return false, ErrDBNotConfigured
	}

	var exists bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE no_telp = ? AND id <> ?)`, noTelp, excludeID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check phone existence excluding id: %w", err)
	}
	return exists, nil
}

// FindByID retrieves a user by primary key ID.
func (r *MySQLUserRepository) FindByID(ctx context.Context, id int) (*models.User, error) {
	if r.q == nil {
		return nil, ErrDBNotConfigured
	}

	const query = `
		SELECT id, nama, email, no_telp, kata_sandi, is_admin, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1`

	var user models.User
	err := r.q.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Nama,
		&user.Email,
		&user.NoTelp,
		&user.KataSandi,
		&user.IsAdmin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	return &user, nil
}

// Update updates mutable user profile columns (nama, email, no_telp) for user.ID.
func (r *MySQLUserRepository) Update(ctx context.Context, user *models.User) error {
	if r.q == nil {
		return ErrDBNotConfigured
	}

	const query = `UPDATE users SET nama = ?, email = ?, no_telp = ? WHERE id = ?`
	_, err := r.q.ExecContext(ctx, query, user.Nama, user.Email, user.NoTelp, user.ID)
	if err != nil {
		mapped := mapMySQLDuplicateErr(err)
		if errors.Is(mapped, ErrDuplicateEmail) || errors.Is(mapped, ErrDuplicateNoTelp) {
			return mapped
		}
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}
