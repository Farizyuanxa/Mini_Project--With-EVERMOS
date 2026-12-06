package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/utils"
)

type mockUserRepo struct {
	existsByEmailFn            func(ctx context.Context, email string) (bool, error)
	existsByNoTelpFn           func(ctx context.Context, noTelp string) (bool, error)
	existsByEmailExcludingIDFn func(ctx context.Context, email string, excludeID int) (bool, error)
	existsByNoTelpExclIDFn     func(ctx context.Context, noTelp string, excludeID int) (bool, error)
	createFn                   func(ctx context.Context, user *models.User) error
	findFn                     func(ctx context.Context, identifier string) (*models.User, error)
	findByIDFn                 func(ctx context.Context, id int) (*models.User, error)
	updateFn                   func(ctx context.Context, user *models.User) error
}

func (m *mockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if m.existsByEmailFn != nil {
		return m.existsByEmailFn(ctx, email)
	}
	return false, nil
}

func (m *mockUserRepo) ExistsByNoTelp(ctx context.Context, noTelp string) (bool, error) {
	if m.existsByNoTelpFn != nil {
		return m.existsByNoTelpFn(ctx, noTelp)
	}
	return false, nil
}

func (m *mockUserRepo) ExistsByEmailExcludingID(ctx context.Context, email string, excludeID int) (bool, error) {
	if m.existsByEmailExcludingIDFn != nil {
		return m.existsByEmailExcludingIDFn(ctx, email, excludeID)
	}
	return false, nil
}

func (m *mockUserRepo) ExistsByNoTelpExcludingID(ctx context.Context, noTelp string, excludeID int) (bool, error) {
	if m.existsByNoTelpExclIDFn != nil {
		return m.existsByNoTelpExclIDFn(ctx, noTelp, excludeID)
	}
	return false, nil
}

func (m *mockUserRepo) Create(ctx context.Context, user *models.User) error {
	if m.createFn != nil {
		return m.createFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) FindByEmailOrNoTelp(ctx context.Context, identifier string) (*models.User, error) {
	if m.findFn != nil {
		return m.findFn(ctx, identifier)
	}
	return nil, repository.ErrNotFound
}

func (m *mockUserRepo) FindByID(ctx context.Context, id int) (*models.User, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, repository.ErrNotFound
}

func (m *mockUserRepo) Update(ctx context.Context, user *models.User) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}

type mockTokoRepo struct {
	createFn       func(ctx context.Context, toko *models.Toko) error
	findByUserIDFn func(ctx context.Context, userID int) (*models.Toko, error)
}

func (m *mockTokoRepo) Create(ctx context.Context, toko *models.Toko) error {
	if m.createFn != nil {
		return m.createFn(ctx, toko)
	}
	return nil
}

func (m *mockTokoRepo) FindByUserID(ctx context.Context, userID int) (*models.Toko, error) {
	if m.findByUserIDFn != nil {
		return m.findByUserIDFn(ctx, userID)
	}
	return nil, repository.ErrNotFound
}

type mockTransactor struct {
	repos      repository.TxRepos
	called     bool
	committed  bool
	rolledBack bool
}

func (m *mockTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos repository.TxRepos) error) error {
	m.called = true
	err := fn(ctx, m.repos)
	if err != nil {
		m.rolledBack = true
		return err
	}
	m.committed = true
	return nil
}

func TestAuthUsecase_Register(t *testing.T) {
	jwtMgr := utils.NewJWTManager("test-secret", time.Hour)

	t.Run("success creates user and default toko atomically", func(t *testing.T) {
		var savedUser *models.User
		var savedToko *models.Toko

		userRepo := &mockUserRepo{
			createFn: func(ctx context.Context, user *models.User) error {
				user.ID = 101
				copyUser := *user
				savedUser = &copyUser
				return nil
			},
		}
		tokoRepo := &mockTokoRepo{
			createFn: func(ctx context.Context, toko *models.Toko) error {
				toko.ID = 202
				copyToko := *toko
				savedToko = &copyToko
				return nil
			},
		}
		txMgr := &mockTransactor{
			repos: repository.TxRepos{Users: userRepo, Toko: tokoRepo},
		}

		uc := NewAuthUsecase(userRepo, tokoRepo, txMgr, jwtMgr)
		res, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "Budi Santoso",
			Email:     "Budi@Example.com",
			NoTelp:    "081234567890",
			KataSandi: "rahasia123",
		})
		if err != nil {
			t.Fatalf("Register returned error: %v", err)
		}

		if !txMgr.called || !txMgr.committed || txMgr.rolledBack {
			t.Fatalf("expected transaction committed without rollback, got called=%v committed=%v rolledBack=%v", txMgr.called, txMgr.committed, txMgr.rolledBack)
		}
		if res.User.ID != 101 || res.User.Email != "budi@example.com" {
			t.Fatalf("unexpected created user: %+v", res.User)
		}
		if savedUser == nil || savedUser.KataSandi == "rahasia123" || !utils.VerifyPassword("rahasia123", savedUser.KataSandi) {
			t.Fatal("expected password to be hashed and verifiable")
		}
		if savedToko == nil || res.Toko.ID != 202 || res.Toko.UserID != 101 || res.Toko.NamaToko != "Toko Budi Santoso" {
			t.Fatalf("unexpected created toko: %+v", res.Toko)
		}
	})

	t.Run("duplicate email returns ErrEmailAlreadyExists without starting tx", func(t *testing.T) {
		userRepo := &mockUserRepo{
			existsByEmailFn: func(ctx context.Context, email string) (bool, error) {
				return true, nil
			},
		}
		txMgr := &mockTransactor{repos: repository.TxRepos{Users: userRepo, Toko: &mockTokoRepo{}}}
		uc := NewAuthUsecase(userRepo, &mockTokoRepo{}, txMgr, jwtMgr)

		_, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "Budi",
			Email:     "budi@example.com",
			NoTelp:    "081234567890",
			KataSandi: "rahasia123",
		})
		if !errors.Is(err, ErrEmailAlreadyExists) {
			t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
		}
		if txMgr.called {
			t.Fatal("expected transaction not to start on duplicate email")
		}
	})

	t.Run("duplicate phone returns ErrNoTelpAlreadyExists without starting tx", func(t *testing.T) {
		userRepo := &mockUserRepo{
			existsByNoTelpFn: func(ctx context.Context, noTelp string) (bool, error) {
				return true, nil
			},
		}
		txMgr := &mockTransactor{repos: repository.TxRepos{Users: userRepo, Toko: &mockTokoRepo{}}}
		uc := NewAuthUsecase(userRepo, &mockTokoRepo{}, txMgr, jwtMgr)

		_, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "Budi",
			Email:     "budi@example.com",
			NoTelp:    "081234567890",
			KataSandi: "rahasia123",
		})
		if !errors.Is(err, ErrNoTelpAlreadyExists) {
			t.Fatalf("expected ErrNoTelpAlreadyExists, got %v", err)
		}
		if txMgr.called {
			t.Fatal("expected transaction not to start on duplicate phone")
		}
	})

	t.Run("rolls back transaction when toko creation fails", func(t *testing.T) {
		tokoErr := errors.New("insert toko failed")
		userRepo := &mockUserRepo{
			createFn: func(ctx context.Context, user *models.User) error {
				user.ID = 10
				return nil
			},
		}
		tokoRepo := &mockTokoRepo{
			createFn: func(ctx context.Context, toko *models.Toko) error {
				return tokoErr
			},
		}
		txMgr := &mockTransactor{repos: repository.TxRepos{Users: userRepo, Toko: tokoRepo}}
		uc := NewAuthUsecase(userRepo, tokoRepo, txMgr, jwtMgr)

		_, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "Budi",
			Email:     "budi@example.com",
			NoTelp:    "081234567890",
			KataSandi: "rahasia123",
		})
		if !errors.Is(err, tokoErr) {
			t.Fatalf("expected tokoErr, got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback=true committed=false, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("rolls back transaction when user creation fails", func(t *testing.T) {
		userErr := errors.New("insert user failed")
		userRepo := &mockUserRepo{
			createFn: func(ctx context.Context, user *models.User) error {
				return userErr
			},
		}
		txMgr := &mockTransactor{repos: repository.TxRepos{Users: userRepo, Toko: &mockTokoRepo{}}}
		uc := NewAuthUsecase(userRepo, &mockTokoRepo{}, txMgr, jwtMgr)

		_, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "Budi",
			Email:     "budi@example.com",
			NoTelp:    "081234567890",
			KataSandi: "rahasia123",
		})
		if !errors.Is(err, userErr) {
			t.Fatalf("expected userErr, got %v", err)
		}
		if !txMgr.rolledBack || txMgr.committed {
			t.Fatalf("expected rollback=true committed=false, got rolledBack=%v committed=%v", txMgr.rolledBack, txMgr.committed)
		}
	})

	t.Run("validation errors reject invalid fields", func(t *testing.T) {
		uc := NewAuthUsecase(&mockUserRepo{}, &mockTokoRepo{}, &mockTransactor{}, jwtMgr)
		_, err := uc.Register(context.Background(), models.RegisterRequest{
			Nama:      "",
			Email:     "bad-email",
			NoTelp:    "123",
			KataSandi: "123",
		})

		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
		for _, field := range []string{"nama", "email", "no_telp", "kata_sandi"} {
			if _, ok := valErr.Fields[field]; !ok {
				t.Fatalf("expected validation error for field %q", field)
			}
		}
	})
}

func TestAuthUsecase_Login(t *testing.T) {
	jwtMgr := utils.NewJWTManager("test-secret", time.Hour)
	hashed, err := utils.HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	user := &models.User{
		ID:        5,
		Nama:      "Siti",
		Email:     "siti@example.com",
		NoTelp:    "081298765432",
		KataSandi: hashed,
		IsAdmin:   false,
	}
	toko := &models.Toko{
		ID:       55,
		UserID:   5,
		NamaToko: "Toko Siti",
	}

	userRepo := &mockUserRepo{
		findFn: func(ctx context.Context, identifier string) (*models.User, error) {
			if identifier == user.Email || identifier == user.NoTelp {
				return user, nil
			}
			return nil, repository.ErrNotFound
		},
	}
	tokoRepo := &mockTokoRepo{
		findByUserIDFn: func(ctx context.Context, userID int) (*models.Toko, error) {
			if userID == user.ID {
				return toko, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	uc := NewAuthUsecase(userRepo, tokoRepo, &mockTransactor{}, jwtMgr)

	t.Run("login by email returns valid JWT with claims", func(t *testing.T) {
		res, err := uc.Login(context.Background(), models.LoginRequest{
			Email:     "SITI@Example.com",
			KataSandi: "rahasia123",
		})
		if err != nil {
			t.Fatalf("Login returned error: %v", err)
		}

		claims, err := jwtMgr.ValidateToken(res.Token)
		if err != nil {
			t.Fatalf("ValidateToken failed: %v", err)
		}
		if claims.UserID != 5 || claims.IsAdmin || claims.TokoID != 55 {
			t.Fatalf("unexpected JWT claims: %+v", claims)
		}
	})

	t.Run("login by no_telp returns valid JWT with claims", func(t *testing.T) {
		res, err := uc.Login(context.Background(), models.LoginRequest{
			NoTelp:    "081298765432",
			KataSandi: "rahasia123",
		})
		if err != nil {
			t.Fatalf("Login returned error: %v", err)
		}

		claims, err := jwtMgr.ValidateToken(res.Token)
		if err != nil {
			t.Fatalf("ValidateToken failed: %v", err)
		}
		if claims.UserID != 5 || claims.TokoID != 55 {
			t.Fatalf("unexpected JWT claims: %+v", claims)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, err := uc.Login(context.Background(), models.LoginRequest{
			Email:     "siti@example.com",
			KataSandi: "wrong-password",
		})
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("unknown user returns ErrInvalidCredentials", func(t *testing.T) {
		_, err := uc.Login(context.Background(), models.LoginRequest{
			Email:     "nobody@example.com",
			KataSandi: "rahasia123",
		})
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})
}
