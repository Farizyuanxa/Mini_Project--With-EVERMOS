package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

var (
	// ErrDBNotConfigured indicates that a *sql.DB connection has not been initialized yet.
	ErrDBNotConfigured = errors.New("database connection is not configured")
	// ErrNotFound indicates that the requested record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrDuplicateEmail indicates a unique constraint conflict on users.email.
	ErrDuplicateEmail = errors.New("email already exists")
	// ErrDuplicateNoTelp indicates a unique constraint conflict on users.no_telp.
	ErrDuplicateNoTelp = errors.New("phone number already exists")
	// ErrDuplicateKategori indicates a unique constraint conflict on kategori.nama_kategori.
	ErrDuplicateKategori = errors.New("kategori already exists")
	// ErrForeignKeyConstraint indicates an operation is blocked by a foreign key reference.
	ErrForeignKeyConstraint = errors.New("record is referenced by other data")
	// ErrInsufficientStock indicates requested quantity exceeds available product stock.
	ErrInsufficientStock = errors.New("Stok tidak mencukupi")
)

// DBTX abstracts query execution across *sql.DB and *sql.Tx.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// normalizeDBTX converts typed-nil *sql.DB or *sql.Tx values into untyped nil
// to prevent nil-pointer dereference when callers pass a nil *sql.DB.
func normalizeDBTX(q DBTX) DBTX {
	switch v := q.(type) {
	case nil:
		return nil
	case *sql.DB:
		if v == nil {
			return nil
		}
	case *sql.Tx:
		if v == nil {
			return nil
		}
	}
	return q
}

// TxRepos bundles transaction-scoped repositories passed into WithinTransaction.
type TxRepos struct {
	Users     UserRepository
	Toko      TokoRepository
	Alamat    AlamatRepository
	Produk    ProdukRepository
	Transaksi TransaksiRepository
}

// Transactor executes a function inside an atomic database transaction.
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos TxRepos) error) error
}

// MySQLTransactor implements Transactor using *sql.DB.
type MySQLTransactor struct {
	db *sql.DB
}

// NewMySQLTransactor creates a MySQLTransactor for atomic multi-table operations.
func NewMySQLTransactor(db *sql.DB) Transactor {
	return &MySQLTransactor{db: db}
}

// WithinTransaction runs fn inside a database transaction, rolling back on error or panic.
func (t *MySQLTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos TxRepos) error) error {
	if t.db == nil {
		return ErrDBNotConfigured
	}

	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	repos := TxRepos{
		Users:     NewMySQLUserRepository(tx),
		Toko:      NewMySQLTokoRepository(tx),
		Alamat:    NewMySQLAlamatRepository(tx),
		Produk:    NewMySQLProdukRepository(tx),
		Transaksi: NewMySQLTransaksiRepository(tx),
	}

	if err := fn(ctx, repos); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	committed = true
	return nil
}

// HealthRepository defines persistence checks for service health.
type HealthRepository interface {
	Ping(ctx context.Context) error
}

// MySQLHealthRepository checks connectivity against a MySQL *sql.DB instance.
type MySQLHealthRepository struct {
	db *sql.DB
}

// NewMySQLHealthRepository constructs a HealthRepository backed by MySQL.
func NewMySQLHealthRepository(db *sql.DB) HealthRepository {
	return &MySQLHealthRepository{db: db}
}

// Ping verifies database connectivity or returns ErrDBNotConfigured when db is nil.
func (r *MySQLHealthRepository) Ping(ctx context.Context) error {
	if r.db == nil {
		return ErrDBNotConfigured
	}
	return r.db.PingContext(ctx)
}

func mapMySQLDuplicateErr(err error) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) {
		return err
	}

	if mysqlErr.Number == 1451 {
		return ErrForeignKeyConstraint
	}
	if mysqlErr.Number != 1062 {
		return err
	}

	msg := strings.ToLower(mysqlErr.Message)
	switch {
	case strings.Contains(msg, "email"):
		return ErrDuplicateEmail
	case strings.Contains(msg, "no_telp"):
		return ErrDuplicateNoTelp
	case strings.Contains(msg, "nama_kategori"):
		return ErrDuplicateKategori
	default:
		return err
	}
}
