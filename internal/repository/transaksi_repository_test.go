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
)

type txCheckoutStubState struct {
	mu               sync.Mutex
	queries          []string
	begun            int
	committed        int
	rolledBack       int
	deductAffected   int64
	failDetailInsert bool
	lastID           int64
}

type txCheckoutStubDriver struct {
	state *txCheckoutStubState
}

func (d *txCheckoutStubDriver) Open(name string) (driver.Conn, error) {
	return &txCheckoutStubConn{state: d.state}, nil
}

type txCheckoutStubConn struct {
	state *txCheckoutStubState
}

func (c *txCheckoutStubConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *txCheckoutStubConn) Close() error                              { return nil }
func (c *txCheckoutStubConn) Begin() (driver.Tx, error)                 { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *txCheckoutStubConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.begun++
	return &txCheckoutStubTx{state: c.state}, nil
}

func (c *txCheckoutStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	if strings.Contains(query, "UPDATE produk SET stok = stok - ?") {
		return stubResult{rows: c.state.deductAffected}, nil
	}
	if strings.Contains(query, "INSERT INTO detail_transaksi") && c.state.failDetailInsert {
		return nil, errors.New("simulated detail insert failure")
	}

	c.state.lastID++
	return stubResult{lastID: c.state.lastID, rows: 1}, nil
}

func (c *txCheckoutStubConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	c.state.queries = append(c.state.queries, query)
	c.state.mu.Unlock()

	switch {
	case strings.Contains(query, "FROM alamat"):
		return &alamatStubRows{}, nil
	case strings.Contains(query, "FROM produk"):
		return &kpProdukRows{}, nil
	case strings.Contains(query, "FROM transaksi"):
		return &txStubRows{}, nil
	default:
		return &txStubRows{done: true}, nil
	}
}

type txCheckoutStubTx struct {
	state *txCheckoutStubState
}

func (t *txCheckoutStubTx) Commit() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.committed++
	return nil
}

func (t *txCheckoutStubTx) Rollback() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.rolledBack++
	return nil
}

type txStubRows struct {
	done bool
}

func (r *txStubRows) Columns() []string {
	return []string{"id", "user_id", "alamat_id", "total_harga", "harga_doku", "kode_invoice", "created_at"}
}
func (r *txStubRows) Close() error { return nil }
func (r *txStubRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = int64(50)
	dest[1] = int64(7)
	dest[2] = int64(15)
	dest[3] = float64(300000)
	dest[4] = float64(300000)
	dest[5] = "INV-123"
	dest[6] = time.Now().UTC()
	return nil
}

var (
	txDriverMu      sync.Mutex
	txDriverCounter int
)

func openTxCheckoutStubDB(t *testing.T, state *txCheckoutStubState) *sql.DB {
	t.Helper()
	txDriverMu.Lock()
	txDriverCounter++
	name := fmt.Sprintf("evermos_tx_stub_%d", txDriverCounter)
	txDriverMu.Unlock()

	sql.Register(name, &txCheckoutStubDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestTransaksiRepository_TransactionAndAntiIDOR(t *testing.T) {
	t.Run("commits atomic checkout sequence across alamat, produk, log_produk, transaksi, and detail_transaksi", func(t *testing.T) {
		state := &txCheckoutStubState{deductAffected: 1}
		db := openTxCheckoutStubDB(t, state)
		txMgr := NewMySQLTransactor(db)

		err := txMgr.WithinTransaction(context.Background(), func(ctx context.Context, repos TxRepos) error {
			if _, err := repos.Alamat.FindByIDAndUserID(ctx, 15, 7); err != nil {
				return err
			}
			p, err := repos.Produk.FindByIDForUpdate(ctx, 21)
			if err != nil {
				return err
			}
			if err := repos.Produk.DeductStock(ctx, p.ID, 2); err != nil {
				return err
			}
			lp := &models.LogProduk{
				ProdukID:   p.ID,
				TokoID:     p.TokoID,
				KategoriID: p.KategoriID,
				NamaProduk: p.NamaProduk,
				Harga:      p.Harga,
			}
			if err := repos.Transaksi.CreateLogProduk(ctx, lp); err != nil {
				return err
			}
			txHeader := &models.Transaksi{
				UserID:      7,
				AlamatID:    15,
				TotalHarga:  p.Harga * 2,
				HargaDoku:   p.Harga * 2,
				KodeInvoice: "INV-TEST-1",
			}
			if err := repos.Transaksi.CreateTransaksi(ctx, txHeader); err != nil {
				return err
			}
			return repos.Transaksi.CreateDetailTransaksi(ctx, &models.DetailTransaksi{
				TransaksiID: txHeader.ID,
				LogProdukID: lp.ID,
				TokoID:      p.TokoID,
				Kuantitas:   2,
				HargaTotal:  p.Harga * 2,
			})
		})
		if err != nil {
			t.Fatalf("WithinTransaction failed: %v", err)
		}
		if state.begun != 1 || state.committed != 1 || state.rolledBack != 0 {
			t.Fatalf("unexpected tx counts: begun=%d committed=%d rolledBack=%d", state.begun, state.committed, state.rolledBack)
		}
	})

	t.Run("rolls back when DeductStock affects 0 rows (ErrInsufficientStock)", func(t *testing.T) {
		state := &txCheckoutStubState{deductAffected: 0}
		db := openTxCheckoutStubDB(t, state)
		txMgr := NewMySQLTransactor(db)

		err := txMgr.WithinTransaction(context.Background(), func(ctx context.Context, repos TxRepos) error {
			return repos.Produk.DeductStock(ctx, 21, 5)
		})
		if !errors.Is(err, ErrInsufficientStock) {
			t.Fatalf("expected ErrInsufficientStock, got %v", err)
		}
		if state.committed != 0 || state.rolledBack != 1 {
			t.Fatalf("expected rollback without commit, got committed=%d rolledBack=%d", state.committed, state.rolledBack)
		}
	})

	t.Run("rolls back when detail_transaksi insert fails", func(t *testing.T) {
		state := &txCheckoutStubState{deductAffected: 1, failDetailInsert: true}
		db := openTxCheckoutStubDB(t, state)
		txMgr := NewMySQLTransactor(db)

		err := txMgr.WithinTransaction(context.Background(), func(ctx context.Context, repos TxRepos) error {
			return repos.Transaksi.CreateDetailTransaksi(ctx, &models.DetailTransaksi{
				TransaksiID: 1,
				LogProdukID: 1,
				TokoID:      1,
				Kuantitas:   1,
				HargaTotal:  1000,
			})
		})
		if err == nil {
			t.Fatal("expected error when detail_transaksi insert fails")
		}
		if state.committed != 0 || state.rolledBack != 1 {
			t.Fatalf("expected rollback without commit, got committed=%d rolledBack=%d", state.committed, state.rolledBack)
		}
	})

	t.Run("FindByIDAndUserID enforces WHERE id = ? AND user_id = ?", func(t *testing.T) {
		state := &txCheckoutStubState{}
		repo := NewMySQLTransaksiRepository(openTxCheckoutStubDB(t, state))

		txRecord, err := repo.FindByIDAndUserID(context.Background(), 50, 7)
		if err != nil {
			t.Fatalf("FindByIDAndUserID failed: %v", err)
		}
		if txRecord.ID != 50 || txRecord.UserID != 7 {
			t.Fatalf("unexpected transaksi record: %+v", txRecord)
		}
		if len(state.queries) != 1 || !strings.Contains(state.queries[0], "WHERE id = ? AND user_id = ?") {
			t.Fatalf("expected WHERE id = ? AND user_id = ? in query, got %v", state.queries)
		}
	})
}
