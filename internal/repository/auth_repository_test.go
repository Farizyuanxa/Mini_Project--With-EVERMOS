package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"evermos-api/internal/models"
)

type stubTxState struct {
	mu           sync.Mutex
	failToko     bool
	begun        int
	committed    int
	rolledBack   int
	insertedUser bool
	insertedToko bool
}

type stubDriver struct {
	state *stubTxState
}

func (d *stubDriver) Open(name string) (driver.Conn, error) {
	return &stubConn{state: d.state}, nil
}

type stubConn struct {
	state *stubTxState
}

func (c *stubConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *stubConn) Close() error                              { return nil }
func (c *stubConn) Begin() (driver.Tx, error)                 { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *stubConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.begun++
	return &stubTx{state: c.state}, nil
}

func (c *stubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	if strings.Contains(query, "INSERT INTO users") {
		c.state.insertedUser = true
		return stubResult{lastID: 11, rows: 1}, nil
	}
	if strings.Contains(query, "INSERT INTO toko") {
		if c.state.failToko {
			return nil, errors.New("simulated toko insert failure")
		}
		c.state.insertedToko = true
		return stubResult{lastID: 77, rows: 1}, nil
	}
	return driver.RowsAffected(1), nil
}

type stubResult struct {
	lastID int64
	rows   int64
}

func (r stubResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r stubResult) RowsAffected() (int64, error) { return r.rows, nil }

type stubTx struct {
	state *stubTxState
}

func (t *stubTx) Commit() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.committed++
	return nil
}

func (t *stubTx) Rollback() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.rolledBack++
	return nil
}

var (
	stubDriverMu      sync.Mutex
	stubDriverCounter int
)

func openStubDB(t *testing.T, state *stubTxState) *sql.DB {
	t.Helper()

	stubDriverMu.Lock()
	stubDriverCounter++
	driverName := fmt.Sprintf("evermos_stub_tx_%d", stubDriverCounter)
	stubDriverMu.Unlock()

	sql.Register(driverName, &stubDriver{state: state})
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func TestMySQLTransactor_WithinTransaction(t *testing.T) {
	t.Run("commits when user and toko inserts succeed", func(t *testing.T) {
		state := &stubTxState{}
		db := openStubDB(t, state)
		txManager := NewMySQLTransactor(db)

		err := txManager.WithinTransaction(context.Background(), func(ctx context.Context, repos TxRepos) error {
			user := &models.User{
				Nama:      "Budi",
				Email:     "budi@example.com",
				NoTelp:    "081234567890",
				KataSandi: "hashed",
			}
			if err := repos.Users.Create(ctx, user); err != nil {
				return err
			}
			toko := &models.Toko{
				UserID:   user.ID,
				NamaToko: "Toko Budi",
			}
			return repos.Toko.Create(ctx, toko)
		})
		if err != nil {
			t.Fatalf("WithinTransaction failed: %v", err)
		}

		if state.begun != 1 || state.committed != 1 || state.rolledBack != 0 {
			t.Fatalf("unexpected tx counts: begun=%d committed=%d rolledBack=%d", state.begun, state.committed, state.rolledBack)
		}
		if !state.insertedUser || !state.insertedToko {
			t.Fatalf("expected both inserts to execute, got user=%v toko=%v", state.insertedUser, state.insertedToko)
		}
	})

	t.Run("rolls back when toko insert fails", func(t *testing.T) {
		state := &stubTxState{failToko: true}
		db := openStubDB(t, state)
		txManager := NewMySQLTransactor(db)

		err := txManager.WithinTransaction(context.Background(), func(ctx context.Context, repos TxRepos) error {
			user := &models.User{
				Nama:      "Budi",
				Email:     "budi@example.com",
				NoTelp:    "081234567890",
				KataSandi: "hashed",
			}
			if err := repos.Users.Create(ctx, user); err != nil {
				return err
			}
			toko := &models.Toko{
				UserID:   user.ID,
				NamaToko: "Toko Budi",
			}
			return repos.Toko.Create(ctx, toko)
		})
		if err == nil {
			t.Fatal("expected error from failing toko insert")
		}

		if state.begun != 1 || state.committed != 0 || state.rolledBack != 1 {
			t.Fatalf("expected rollback without commit, got begun=%d committed=%d rolledBack=%d", state.begun, state.committed, state.rolledBack)
		}
	})

	t.Run("nil db returns ErrDBNotConfigured", func(t *testing.T) {
		var nilDB *sql.DB
		userRepo := NewMySQLUserRepository(nilDB)
		if _, err := userRepo.ExistsByEmail(context.Background(), "a@b.com"); !errors.Is(err, ErrDBNotConfigured) {
			t.Fatalf("expected ErrDBNotConfigured, got %v", err)
		}
		if err := NewMySQLTransactor(nil).WithinTransaction(context.Background(), nil); !errors.Is(err, ErrDBNotConfigured) {
			t.Fatalf("expected ErrDBNotConfigured, got %v", err)
		}
	})
}
