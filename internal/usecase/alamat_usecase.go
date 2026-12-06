package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/emsifa"
)

var (
	// ErrAlamatNotFound indicates the requested address does not exist or is not owned by the user.
	ErrAlamatNotFound = errors.New("alamat not found")
	// ErrInvalidProvince indicates id_provinsi was not found in EMSIFA.
	ErrInvalidProvince = errors.New("invalid id_provinsi")
	// ErrInvalidRegency indicates id_kota was not found under the specified id_provinsi in EMSIFA.
	ErrInvalidRegency = errors.New("invalid id_kota for the given id_provinsi")
	// ErrWilayahUnavailable indicates the external EMSIFA API could not be reached or returned an error.
	ErrWilayahUnavailable = errors.New("wilayah service unavailable")
)

// AlamatUsecase defines CRUD operations for user shipping addresses with EMSIFA validation.
type AlamatUsecase interface {
	List(ctx context.Context, userID int) ([]models.Alamat, error)
	GetByID(ctx context.Context, userID, alamatID int) (*models.Alamat, error)
	Create(ctx context.Context, userID int, req models.AlamatRequest) (*models.Alamat, error)
	Update(ctx context.Context, userID, alamatID int, req models.AlamatRequest) (*models.Alamat, error)
	Delete(ctx context.Context, userID, alamatID int) error
}

type alamatUsecase struct {
	alamatRepo   repository.AlamatRepository
	emsifaClient emsifa.Client
}

// NewAlamatUsecase creates a new AlamatUsecase.
func NewAlamatUsecase(alamatRepo repository.AlamatRepository, emsifaClient emsifa.Client) AlamatUsecase {
	return &alamatUsecase{
		alamatRepo:   alamatRepo,
		emsifaClient: emsifaClient,
	}
}

// List returns all addresses owned by userID.
func (u *alamatUsecase) List(ctx context.Context, userID int) ([]models.Alamat, error) {
	list, err := u.alamatRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list alamat: %w", err)
	}
	return list, nil
}

// GetByID returns a single address strictly owned by userID.
func (u *alamatUsecase) GetByID(ctx context.Context, userID, alamatID int) (*models.Alamat, error) {
	alamat, err := u.alamatRepo.FindByIDAndUserID(ctx, alamatID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAlamatNotFound
		}
		return nil, fmt.Errorf("get alamat by id: %w", err)
	}
	return alamat, nil
}

// Create validates input and regional IDs against EMSIFA, auto-filling province/city names.
func (u *alamatUsecase) Create(ctx context.Context, userID int, req models.AlamatRequest) (*models.Alamat, error) {
	cleaned, err := validateAlamatRequest(req)
	if err != nil {
		return nil, err
	}

	provName, regName, err := u.resolveWilayah(ctx, cleaned.IDProvinsi, cleaned.IDKota)
	if err != nil {
		return nil, err
	}

	alamat := &models.Alamat{
		UserID:         userID,
		JudulAlamat:    cleaned.JudulAlamat,
		NamaPenerima:   cleaned.NamaPenerima,
		NoTelpPenerima: cleaned.NoTelpPenerima,
		DetailAlamat:   cleaned.DetailAlamat,
		IDProvinsi:     cleaned.IDProvinsi,
		NamaProvinsi:   provName,
		IDKota:         cleaned.IDKota,
		NamaKota:       regName,
	}

	if err := u.alamatRepo.Create(ctx, alamat); err != nil {
		return nil, fmt.Errorf("create alamat: %w", err)
	}
	return alamat, nil
}

// Update verifies ownership, validates input and regional IDs against EMSIFA, and updates the address.
func (u *alamatUsecase) Update(ctx context.Context, userID, alamatID int, req models.AlamatRequest) (*models.Alamat, error) {
	cleaned, err := validateAlamatRequest(req)
	if err != nil {
		return nil, err
	}

	existing, err := u.alamatRepo.FindByIDAndUserID(ctx, alamatID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAlamatNotFound
		}
		return nil, fmt.Errorf("find alamat for update: %w", err)
	}

	provName, regName, err := u.resolveWilayah(ctx, cleaned.IDProvinsi, cleaned.IDKota)
	if err != nil {
		return nil, err
	}

	existing.JudulAlamat = cleaned.JudulAlamat
	existing.NamaPenerima = cleaned.NamaPenerima
	existing.NoTelpPenerima = cleaned.NoTelpPenerima
	existing.DetailAlamat = cleaned.DetailAlamat
	existing.IDProvinsi = cleaned.IDProvinsi
	existing.NamaProvinsi = provName
	existing.IDKota = cleaned.IDKota
	existing.NamaKota = regName

	if err := u.alamatRepo.UpdateByIDAndUserID(ctx, existing); err != nil {
		return nil, fmt.Errorf("update alamat: %w", err)
	}
	return existing, nil
}

// Delete removes an address strictly owned by userID.
func (u *alamatUsecase) Delete(ctx context.Context, userID, alamatID int) error {
	if err := u.alamatRepo.DeleteByIDAndUserID(ctx, alamatID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrAlamatNotFound
		}
		return fmt.Errorf("delete alamat: %w", err)
	}
	return nil
}

func (u *alamatUsecase) resolveWilayah(ctx context.Context, idProvinsi, idKota string) (string, string, error) {
	if u.emsifaClient == nil {
		return "", "", ErrWilayahUnavailable
	}

	provName, regName, err := u.emsifaClient.ValidateProvinceAndRegency(ctx, idProvinsi, idKota)
	if err != nil {
		switch {
		case errors.Is(err, emsifa.ErrProvinceNotFound):
			return "", "", ErrInvalidProvince
		case errors.Is(err, emsifa.ErrRegencyNotFound):
			return "", "", ErrInvalidRegency
		default:
			return "", "", ErrWilayahUnavailable
		}
	}
	return provName, regName, nil
}

func validateAlamatRequest(req models.AlamatRequest) (models.AlamatRequest, error) {
	cleaned := models.AlamatRequest{
		JudulAlamat:    strings.TrimSpace(req.JudulAlamat),
		NamaPenerima:   strings.TrimSpace(req.NamaPenerima),
		NoTelpPenerima: strings.TrimSpace(req.NoTelpPenerima),
		DetailAlamat:   strings.TrimSpace(req.DetailAlamat),
		IDProvinsi:     strings.TrimSpace(req.IDProvinsi),
		IDKota:         strings.TrimSpace(req.IDKota),
	}

	fields := make(map[string]string)
	if cleaned.JudulAlamat == "" {
		fields["judul_alamat"] = "judul_alamat is required"
	}
	if cleaned.NamaPenerima == "" {
		fields["nama_penerima"] = "nama_penerima is required"
	}
	if cleaned.NoTelpPenerima == "" {
		fields["no_telp_penerima"] = "no_telp_penerima is required"
	} else if !isValidPhoneNumber(cleaned.NoTelpPenerima) {
		fields["no_telp_penerima"] = "no_telp_penerima must be 8-20 characters and contain only digits (optional leading +)"
	}
	if cleaned.DetailAlamat == "" {
		fields["detail_alamat"] = "detail_alamat is required"
	}
	if cleaned.IDProvinsi == "" {
		fields["id_provinsi"] = "id_provinsi is required"
	}
	if cleaned.IDKota == "" {
		fields["id_kota"] = "id_kota is required"
	}

	if len(fields) > 0 {
		return models.AlamatRequest{}, &ValidationError{Fields: fields}
	}
	return cleaned, nil
}
