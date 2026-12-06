package usecase

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/utils"
)

var (
	// ErrEmailAlreadyExists indicates that the submitted email is already registered.
	ErrEmailAlreadyExists = errors.New("email already registered")
	// ErrNoTelpAlreadyExists indicates that the submitted phone number is already registered.
	ErrNoTelpAlreadyExists = errors.New("phone number already registered")
	// ErrInvalidCredentials indicates an unrecognized identifier or incorrect password.
	ErrInvalidCredentials = errors.New("invalid email/phone or password")
)

// ValidationError holds field-level validation errors.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation error"
}

// TokenGenerator issues signed authentication tokens from user and store claims.
type TokenGenerator interface {
	GenerateToken(userID int, isAdmin bool, tokoID int) (string, error)
}

// AuthUsecase defines registration and login business workflows.
type AuthUsecase interface {
	Register(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error)
	Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error)
}

type authUsecase struct {
	userRepo  repository.UserRepository
	tokoRepo  repository.TokoRepository
	txManager repository.Transactor
	tokenGen  TokenGenerator
}

// NewAuthUsecase creates a new AuthUsecase instance.
func NewAuthUsecase(
	userRepo repository.UserRepository,
	tokoRepo repository.TokoRepository,
	txManager repository.Transactor,
	tokenGen TokenGenerator,
) AuthUsecase {
	return &authUsecase{
		userRepo:  userRepo,
		tokoRepo:  tokoRepo,
		txManager: txManager,
		tokenGen:  tokenGen,
	}
}

// Register validates user input, enforces unique email/phone checks, hashes the password,
// and atomically creates both the user and their default store within a DB transaction.
func (u *authUsecase) Register(ctx context.Context, req models.RegisterRequest) (*models.RegisterResponse, error) {
	nama := strings.TrimSpace(req.Nama)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	noTelp := strings.TrimSpace(req.NoTelp)

	if err := validateRegisterInput(nama, email, noTelp, req.KataSandi); err != nil {
		return nil, err
	}

	emailExists, err := u.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("check email duplicate: %w", err)
	}
	if emailExists {
		return nil, ErrEmailAlreadyExists
	}

	phoneExists, err := u.userRepo.ExistsByNoTelp(ctx, noTelp)
	if err != nil {
		return nil, fmt.Errorf("check phone duplicate: %w", err)
	}
	if phoneExists {
		return nil, ErrNoTelpAlreadyExists
	}

	hashedPassword, err := utils.HashPassword(req.KataSandi)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	var (
		createdUser *models.User
		createdToko *models.Toko
	)

	err = u.txManager.WithinTransaction(ctx, func(ctx context.Context, repos repository.TxRepos) error {
		user := &models.User{
			Nama:      nama,
			Email:     email,
			NoTelp:    noTelp,
			KataSandi: hashedPassword,
			IsAdmin:   false,
		}
		if err := repos.Users.Create(ctx, user); err != nil {
			switch {
			case errors.Is(err, repository.ErrDuplicateEmail):
				return ErrEmailAlreadyExists
			case errors.Is(err, repository.ErrDuplicateNoTelp):
				return ErrNoTelpAlreadyExists
			default:
				return err
			}
		}

		toko := &models.Toko{
			UserID:   user.ID,
			NamaToko: "Toko " + user.Nama,
		}
		if err := repos.Toko.Create(ctx, toko); err != nil {
			return err
		}

		createdUser = user
		createdToko = toko
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &models.RegisterResponse{
		User: *createdUser,
		Toko: *createdToko,
	}, nil
}

// Login authenticates a user by email or phone number and returns a signed JWT token.
func (u *authUsecase) Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
	identifier := req.LoginIdentifier()
	fields := make(map[string]string)
	if identifier == "" {
		fields["identifier"] = "email or no_telp is required"
	}
	if req.KataSandi == "" {
		fields["kata_sandi"] = "kata_sandi is required"
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	if strings.Contains(identifier, "@") {
		identifier = strings.ToLower(identifier)
	}

	user, err := u.userRepo.FindByEmailOrNoTelp(ctx, identifier)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	if !utils.VerifyPassword(req.KataSandi, user.KataSandi) {
		return nil, ErrInvalidCredentials
	}

	toko, err := u.tokoRepo.FindByUserID(ctx, user.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find user toko: %w", err)
	}

	tokoID := 0
	if toko != nil {
		tokoID = toko.ID
	}

	token, err := u.tokenGen.GenerateToken(user.ID, user.IsAdmin, tokoID)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &models.LoginResponse{
		Token: token,
		User:  *user,
		Toko:  toko,
	}, nil
}

func validateRegisterInput(nama, email, noTelp, kataSandi string) error {
	fields := make(map[string]string)

	if nama == "" {
		fields["nama"] = "nama is required"
	}

	if email == "" {
		fields["email"] = "email is required"
	} else if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		fields["email"] = "invalid email format"
	}

	if noTelp == "" {
		fields["no_telp"] = "no_telp is required"
	} else if !isValidPhoneNumber(noTelp) {
		fields["no_telp"] = "no_telp must be 8-20 characters and contain only digits (optional leading +)"
	}

	if kataSandi == "" {
		fields["kata_sandi"] = "kata_sandi is required"
	} else if len(kataSandi) < 6 {
		fields["kata_sandi"] = "kata_sandi must be at least 6 characters"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func isValidPhoneNumber(phone string) bool {
	if len(phone) < 8 || len(phone) > 20 {
		return false
	}
	start := 0
	if phone[0] == '+' {
		if len(phone) < 9 {
			return false
		}
		start = 1
	}
	for i := start; i < len(phone); i++ {
		if phone[i] < '0' || phone[i] > '9' {
			return false
		}
	}
	return true
}
