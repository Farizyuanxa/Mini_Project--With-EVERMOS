package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"evermos-api/internal/models"
	"github.com/go-sql-driver/mysql"
)

type kpStubState struct {
	mu           sync.Mutex
	queries      []string
	args         [][]any
	rowsAffected int64
	deleteErr    error
	totalCount   int64
}

type kpStubDriver struct {
	state *kpStubState
}

func (d *kpStubDriver) Open(name string) (driver.Conn, error) {
	return &kpStubConn{state: d.state}, nil
}

type kpStubConn struct {
	state *kpStubState
}

func (c *kpStubConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *kpStubConn) Close() error                              { return nil }
func (c *kpStubConn) Begin() (driver.Tx, error)                 { return nil, nil }

func (c *kpStubConn) record(query string, args []driver.NamedValue) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)
	vals := make([]any, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	c.state.args = append(c.state.args, vals)
}

func (c *kpStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.record(query, args)
	c.state.mu.Lock()
	delErr := c.state.deleteErr
	affected := c.state.rowsAffected
	c.state.mu.Unlock()

	if delErr != nil && strings.Contains(query, "DELETE") {
		return nil, delErr
	}
	return stubResult{lastID: 21, rows: affected}, nil
}

func (c *kpStubConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.record(query, args)
	c.state.mu.Lock()
	total := c.state.totalCount
	c.state.mu.Unlock()

	if strings.Contains(query, "SELECT COUNT(*)") {
		return &kpCountRows{count: total}, nil
	}
	return &kpProdukRows{}, nil
}

type kpCountRows struct {
	count int64
	done  bool
}

func (r *kpCountRows) Columns() []string { return []string{"count"} }
func (r *kpCountRows) Close() error      { return nil }
func (r *kpCountRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.count
	return nil
}

type kpProdukRows struct {
	done bool
}

func (r *kpProdukRows) Columns() []string {
	return []string{
		"id", "toko_id", "kategori_id", "nama_produk", "harga",
		"stok", "deskripsi", "created_at", "updated_at",
	}
}
func (r *kpProdukRows) Close() error { return nil }
func (r *kpProdukRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	now := time.Now().UTC()
	dest[0] = int64(21)
	dest[1] = int64(9)
	dest[2] = int64(3)
	dest[3] = "Baju Koko"
	dest[4] = float64(150000)
	dest[5] = int64(12)
	dest[6] = "Katun premium"
	dest[7] = now
	dest[8] = now
	return nil
}

var (
	kpDriverMu      sync.Mutex
	kpDriverCounter int
)

func openKPStubDB(t *testing.T, state *kpStubState) *sql.DB {
	t.Helper()
	kpDriverMu.Lock()
	kpDriverCounter++
	name := fmt.Sprintf("evermos_kp_stub_%d", kpDriverCounter)
	kpDriverMu.Unlock()

	sql.Register(name, &kpStubDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMySQLProdukRepository_ListAndAntiIDOR(t *testing.T) {
	t.Run("List builds parameterized filter query and pagination LIMIT/OFFSET", func(t *testing.T) {
		state := &kpStubState{totalCount: 25}
		repo := NewMySQLProdukRepository(openKPStubDB(t, state))

		catID := 3
		tokoID := 9
		minHarga := 100000.0
		maxHarga := 200000.0
		items, total, err := repo.List(context.Background(), models.ProdukFilter{
			Page:       2,
			Limit:      5,
			NamaProduk: "Koko",
			CategoryID: &catID,
			TokoID:     &tokoID,
			MinHarga:   &minHarga,
			MaxHarga:   &maxHarga,
		})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		if total != 25 || len(items) != 1 || items[0].ID != 21 {
			t.Fatalf("unexpected list result: total=%d items=%+v", total, items)
		}
		if len(state.queries) != 2 {
			t.Fatalf("expected 2 queries (COUNT + SELECT), got %d", len(state.queries))
		}
		listSQL := state.queries[1]
		for _, fragment := range []string{"nama_produk LIKE ?", "kategori_id = ?", "toko_id = ?", "harga >= ?", "harga <= ?", "LIMIT ? OFFSET ?"} {
			if !strings.Contains(listSQL, fragment) {
				t.Fatalf("expected %q in SQL: %s", fragment, listSQL)
			}
		}
		// Last two args of list query must be limit=5, offset=5
		listArgs := state.args[1]
		if listArgs[len(listArgs)-2] != int64(5) || listArgs[len(listArgs)-1] != int64(5) {
			t.Fatalf("expected LIMIT 5 OFFSET 5, got args=%v", listArgs)
		}
	})

	t.Run("FindByIDAndTokoID, UpdateByIDAndTokoID, DeleteByIDAndTokoID enforce WHERE id = ? AND toko_id = ?", func(t *testing.T) {
		state := &kpStubState{rowsAffected: 1}
		repo := NewMySQLProdukRepository(openKPStubDB(t, state))

		if _, err := repo.FindByIDAndTokoID(context.Background(), 21, 9); err != nil {
			t.Fatalf("FindByIDAndTokoID failed: %v", err)
		}
		if err := repo.UpdateByIDAndTokoID(context.Background(), &models.Produk{
			ID:         21,
			TokoID:     9,
			KategoriID: 3,
			NamaProduk: "Updated",
			Harga:      120000,
			Stok:       5,
		}); err != nil {
			t.Fatalf("UpdateByIDAndTokoID failed: %v", err)
		}
		if err := repo.DeleteByIDAndTokoID(context.Background(), 21, 9); err != nil {
			t.Fatalf("DeleteByIDAndTokoID failed: %v", err)
		}

		for i, q := range state.queries {
			if !strings.Contains(q, "WHERE id = ? AND toko_id = ?") {
				t.Fatalf("query[%d] missing WHERE id = ? AND toko_id = ?: %s", i, q)
			}
		}
	})

	t.Run("DeleteByIDAndTokoID returns ErrNotFound when 0 rows affected", func(t *testing.T) {
		state := &kpStubState{rowsAffected: 0}
		repo := NewMySQLProdukRepository(openKPStubDB(t, state))

		if err := repo.DeleteByIDAndTokoID(context.Background(), 21, 999); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestMySQLKategoriRepository_DeleteErrors(t *testing.T) {
	t.Run("0 rows affected maps to ErrNotFound", func(t *testing.T) {
		state := &kpStubState{rowsAffected: 0}
		repo := NewMySQLKategoriRepository(openKPStubDB(t, state))

		if err := repo.Delete(context.Background(), 10); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("MySQL 1451 FK error maps to ErrForeignKeyConstraint", func(t *testing.T) {
		state := &kpStubState{
			deleteErr: &mysql.MySQLError{Number: 1451, Message: "Cannot delete or update a parent row"},
		}
		repo := NewMySQLKategoriRepository(openKPStubDB(t, state))

		if err := repo.Delete(context.Background(), 10); !errors.Is(err, ErrForeignKeyConstraint) {
			t.Fatalf("expected ErrForeignKeyConstraint, got %v", err)
		}
	})
}
