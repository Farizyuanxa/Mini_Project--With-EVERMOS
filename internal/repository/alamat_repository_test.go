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
	"time"

	"evermos-api/internal/models"
)

type alamatStubState struct {
	mu           sync.Mutex
	queries      []string
	args         [][]any
	rowsAffected int64
	returnNoRows bool
}

type alamatStubDriver struct {
	state *alamatStubState
}

func (d *alamatStubDriver) Open(name string) (driver.Conn, error) {
	return &alamatStubConn{state: d.state}, nil
}

type alamatStubConn struct {
	state *alamatStubState
}

func (c *alamatStubConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *alamatStubConn) Close() error                              { return nil }
func (c *alamatStubConn) Begin() (driver.Tx, error)                 { return nil, nil }

func (c *alamatStubConn) record(query string, args []driver.NamedValue) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)
	vals := make([]any, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	c.state.args = append(c.state.args, vals)
}

func (c *alamatStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.record(query, args)
	c.state.mu.Lock()
	affected := c.state.rowsAffected
	c.state.mu.Unlock()
	return stubResult{lastID: 15, rows: affected}, nil
}

func (c *alamatStubConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.record(query, args)
	c.state.mu.Lock()
	noRows := c.state.returnNoRows
	c.state.mu.Unlock()
	return &alamatStubRows{done: noRows}, nil
}

type alamatStubRows struct {
	done bool
}

func (r *alamatStubRows) Columns() []string {
	return []string{
		"id", "user_id", "judul_alamat", "nama_penerima", "no_telp_penerima",
		"detail_alamat", "id_provinsi", "nama_provinsi", "id_kota", "nama_kota",
		"created_at", "updated_at",
	}
}
func (r *alamatStubRows) Close() error { return nil }
func (r *alamatStubRows) Next(dest []driver.Value) error {
	if r.done {
		return errors.New("EOF")
	}
	r.done = true
	now := time.Now().UTC()
	dest[0] = int64(15)
	dest[1] = int64(7)
	dest[2] = "Rumah"
	dest[3] = "Budi"
	dest[4] = "081234567890"
	dest[5] = "Jl. Merdeka 1"
	dest[6] = "32"
	dest[7] = "JAWA BARAT"
	dest[8] = "3273"
	dest[9] = "KOTA BANDUNG"
	dest[10] = now
	dest[11] = now
	return nil
}

var (
	alamatDriverMu      sync.Mutex
	alamatDriverCounter int
)

func openAlamatStubDB(t *testing.T, state *alamatStubState) *sql.DB {
	t.Helper()
	alamatDriverMu.Lock()
	alamatDriverCounter++
	name := fmt.Sprintf("evermos_alamat_stub_%d", alamatDriverCounter)
	alamatDriverMu.Unlock()

	sql.Register(name, &alamatStubDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMySQLAlamatRepository_AntiIDORQueries(t *testing.T) {
	t.Run("FindByIDAndUserID includes WHERE id = ? AND user_id = ?", func(t *testing.T) {
		state := &alamatStubState{}
		repo := NewMySQLAlamatRepository(openAlamatStubDB(t, state))

		a, err := repo.FindByIDAndUserID(context.Background(), 15, 7)
		if err != nil {
			t.Fatalf("FindByIDAndUserID failed: %v", err)
		}
		if a.ID != 15 || a.UserID != 7 {
			t.Fatalf("unexpected alamat: %+v", a)
		}
		if len(state.queries) != 1 || !strings.Contains(state.queries[0], "WHERE id = ? AND user_id = ?") {
			t.Fatalf("expected WHERE id = ? AND user_id = ? in query, got %v", state.queries)
		}
	})

	t.Run("UpdateByIDAndUserID includes WHERE id = ? AND user_id = ?", func(t *testing.T) {
		state := &alamatStubState{rowsAffected: 1}
		repo := NewMySQLAlamatRepository(openAlamatStubDB(t, state))

		err := repo.UpdateByIDAndUserID(context.Background(), &models.Alamat{
			ID:             15,
			UserID:         7,
			JudulAlamat:    "Kantor",
			NamaPenerima:   "Budi",
			NoTelpPenerima: "081234567890",
			DetailAlamat:   "Jl. Sudirman 2",
			IDProvinsi:     "31",
			NamaProvinsi:   "DKI JAKARTA",
			IDKota:         "3171",
			NamaKota:       "KOTA JAKARTA SELATAN",
		})
		if err != nil {
			t.Fatalf("UpdateByIDAndUserID failed: %v", err)
		}
		if len(state.queries) != 1 || !strings.Contains(state.queries[0], "WHERE id = ? AND user_id = ?") {
			t.Fatalf("expected WHERE id = ? AND user_id = ? in query, got %v", state.queries)
		}
	})

	t.Run("DeleteByIDAndUserID includes WHERE id = ? AND user_id = ? and returns ErrNotFound when 0 rows affected", func(t *testing.T) {
		state := &alamatStubState{rowsAffected: 0}
		repo := NewMySQLAlamatRepository(openAlamatStubDB(t, state))

		err := repo.DeleteByIDAndUserID(context.Background(), 15, 999)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
		if len(state.queries) != 1 || !strings.Contains(state.queries[0], "WHERE id = ? AND user_id = ?") {
			t.Fatalf("expected WHERE id = ? AND user_id = ? in query, got %v", state.queries)
		}
	})
}
