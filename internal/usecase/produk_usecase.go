package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/pkg/utils"
)

var (
	// ErrProdukNotFound indicates the product does not exist or is not owned by the caller's store.
	ErrProdukNotFound = errors.New("produk not found")
	// ErrInvalidKategori indicates the referenced kategori_id does not exist.
	ErrInvalidKategori = errors.New("kategori_id does not exist")
	// ErrNoPhotosProvided indicates a photo upload endpoint was called without any files.
	ErrNoPhotosProvided = errors.New("at least one photo file is required")
	// ErrStoreRequired indicates the authenticated user does not have an associated toko_id claim.
	ErrStoreRequired = errors.New("authenticated store is required")
)

// ProdukUsecase defines product catalog, CRUD (Anti-IDOR), and multi-file photo upload workflows.
type ProdukUsecase interface {
	List(ctx context.Context, filter models.ProdukFilter) (*models.ProdukListResponse, error)
	GetByID(ctx context.Context, produkID int) (*models.ProdukDetailResponse, error)
	Create(ctx context.Context, tokoID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error)
	Update(ctx context.Context, tokoID, produkID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error)
	Delete(ctx context.Context, tokoID, produkID int) error
	UploadPhotos(ctx context.Context, tokoID, produkID int, photos []utils.UploadedFile) ([]models.FotoProduk, error)
}

type produkUsecase struct {
	produkRepo   repository.ProdukRepository
	kategoriRepo repository.KategoriRepository
	fileStorage  utils.FileStorage
}

// NewProdukUsecase constructs a ProdukUsecase.
func NewProdukUsecase(
	produkRepo repository.ProdukRepository,
	kategoriRepo repository.KategoriRepository,
	fileStorage utils.FileStorage,
) ProdukUsecase {
	return &produkUsecase{
		produkRepo:   produkRepo,
		kategoriRepo: kategoriRepo,
		fileStorage:  fileStorage,
	}
}

// List returns filtered, paginated products along with pagination metadata.
func (u *produkUsecase) List(ctx context.Context, filter models.ProdukFilter) (*models.ProdukListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	fields := make(map[string]string)
	if filter.MinHarga != nil && *filter.MinHarga < 0 {
		fields["min_harga"] = "min_harga must be non-negative"
	}
	if filter.MaxHarga != nil && *filter.MaxHarga < 0 {
		fields["max_harga"] = "max_harga must be non-negative"
	}
	if filter.MinHarga != nil && filter.MaxHarga != nil && *filter.MinHarga > *filter.MaxHarga {
		fields["harga"] = "min_harga cannot be greater than max_harga"
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	items, totalData, err := u.produkRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list produk: %w", err)
	}

	totalPage := 0
	if totalData > 0 {
		totalPage = int((totalData + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return &models.ProdukListResponse{
		Items: items,
		Pagination: models.ProdukPaginationMeta{
			TotalData:   totalData,
			TotalPage:   totalPage,
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
		},
	}, nil
}

// GetByID returns a single product along with its attached photo list.
func (u *produkUsecase) GetByID(ctx context.Context, produkID int) (*models.ProdukDetailResponse, error) {
	produk, err := u.produkRepo.FindByID(ctx, produkID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProdukNotFound
		}
		return nil, fmt.Errorf("get produk by id: %w", err)
	}

	photos, err := u.produkRepo.ListPhotosByProdukID(ctx, produk.ID)
	if err != nil {
		return nil, fmt.Errorf("list produk photos: %w", err)
	}

	return &models.ProdukDetailResponse{
		Produk:     *produk,
		FotoProduk: photos,
	}, nil
}

// Create creates a new product owned by tokoID and optionally attaches uploaded photos.
func (u *produkUsecase) Create(ctx context.Context, tokoID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error) {
	if tokoID <= 0 {
		return nil, ErrStoreRequired
	}

	cleaned, err := validateProdukRequest(req)
	if err != nil {
		return nil, err
	}

	if err := u.ensureKategoriExists(ctx, cleaned.KategoriID); err != nil {
		return nil, err
	}

	savedURLs, err := u.savePhotoFiles(photos)
	if err != nil {
		return nil, err
	}

	produk := &models.Produk{
		TokoID:     tokoID,
		KategoriID: cleaned.KategoriID,
		NamaProduk: cleaned.NamaProduk,
		Harga:      cleaned.Harga,
		Stok:       cleaned.Stok,
		Deskripsi:  cleaned.Deskripsi,
	}

	if err := u.produkRepo.Create(ctx, produk); err != nil {
		u.cleanupSavedFiles(savedURLs)
		return nil, fmt.Errorf("create produk: %w", err)
	}

	fotoList, err := u.persistPhotoRecords(ctx, produk.ID, savedURLs)
	if err != nil {
		u.cleanupSavedFiles(savedURLs)
		return nil, err
	}

	return &models.ProdukDetailResponse{
		Produk:     *produk,
		FotoProduk: fotoList,
	}, nil
}

// Update verifies store ownership via (id, toko_id), updates the product, and optionally attaches photos.
func (u *produkUsecase) Update(ctx context.Context, tokoID, produkID int, req models.ProdukRequest, photos []utils.UploadedFile) (*models.ProdukDetailResponse, error) {
	if tokoID <= 0 {
		return nil, ErrStoreRequired
	}

	cleaned, err := validateProdukRequest(req)
	if err != nil {
		return nil, err
	}

	existing, err := u.produkRepo.FindByIDAndTokoID(ctx, produkID, tokoID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProdukNotFound
		}
		return nil, fmt.Errorf("find produk for update: %w", err)
	}

	if err := u.ensureKategoriExists(ctx, cleaned.KategoriID); err != nil {
		return nil, err
	}

	savedURLs, err := u.savePhotoFiles(photos)
	if err != nil {
		return nil, err
	}

	existing.KategoriID = cleaned.KategoriID
	existing.NamaProduk = cleaned.NamaProduk
	existing.Harga = cleaned.Harga
	existing.Stok = cleaned.Stok
	existing.Deskripsi = cleaned.Deskripsi

	if err := u.produkRepo.UpdateByIDAndTokoID(ctx, existing); err != nil {
		u.cleanupSavedFiles(savedURLs)
		return nil, fmt.Errorf("update produk: %w", err)
	}

	if len(savedURLs) > 0 {
		if _, err := u.persistPhotoRecords(ctx, existing.ID, savedURLs); err != nil {
			u.cleanupSavedFiles(savedURLs)
			return nil, err
		}
	}

	fotoList, err := u.produkRepo.ListPhotosByProdukID(ctx, existing.ID)
	if err != nil {
		return nil, fmt.Errorf("list produk photos: %w", err)
	}

	return &models.ProdukDetailResponse{
		Produk:     *existing,
		FotoProduk: fotoList,
	}, nil
}

// Delete removes a product strictly owned by tokoID.
func (u *produkUsecase) Delete(ctx context.Context, tokoID, produkID int) error {
	if tokoID <= 0 {
		return ErrStoreRequired
	}

	if err := u.produkRepo.DeleteByIDAndTokoID(ctx, produkID, tokoID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProdukNotFound
		}
		return fmt.Errorf("delete produk: %w", err)
	}
	return nil
}

// UploadPhotos verifies store ownership, saves uploaded files to storage, and inserts foto_produk rows.
func (u *produkUsecase) UploadPhotos(ctx context.Context, tokoID, produkID int, photos []utils.UploadedFile) ([]models.FotoProduk, error) {
	if tokoID <= 0 {
		return nil, ErrStoreRequired
	}
	if len(photos) == 0 {
		return nil, ErrNoPhotosProvided
	}

	if _, err := u.produkRepo.FindByIDAndTokoID(ctx, produkID, tokoID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProdukNotFound
		}
		return nil, fmt.Errorf("verify produk ownership for photo upload: %w", err)
	}

	savedURLs, err := u.savePhotoFiles(photos)
	if err != nil {
		return nil, err
	}

	createdPhotos, err := u.persistPhotoRecords(ctx, produkID, savedURLs)
	if err != nil {
		u.cleanupSavedFiles(savedURLs)
		return nil, err
	}

	return createdPhotos, nil
}

func (u *produkUsecase) ensureKategoriExists(ctx context.Context, kategoriID int) error {
	if _, err := u.kategoriRepo.FindByID(ctx, kategoriID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrInvalidKategori
		}
		return fmt.Errorf("verify kategori: %w", err)
	}
	return nil
}

func (u *produkUsecase) savePhotoFiles(photos []utils.UploadedFile) ([]string, error) {
	if len(photos) == 0 {
		return nil, nil
	}
	if u.fileStorage == nil {
		return nil, errors.New("file storage is not configured")
	}

	savedURLs := make([]string, 0, len(photos))
	for _, f := range photos {
		urlPath, err := u.fileStorage.SaveProductPhoto(f)
		if err != nil {
			u.cleanupSavedFiles(savedURLs)
			return nil, err
		}
		savedURLs = append(savedURLs, urlPath)
	}
	return savedURLs, nil
}

func (u *produkUsecase) persistPhotoRecords(ctx context.Context, produkID int, urls []string) ([]models.FotoProduk, error) {
	records := make([]models.FotoProduk, 0, len(urls))
	for _, urlPath := range urls {
		foto := &models.FotoProduk{
			ProdukID: produkID,
			URLFoto:  urlPath,
		}
		if err := u.produkRepo.CreatePhoto(ctx, foto); err != nil {
			return nil, fmt.Errorf("create foto_produk record: %w", err)
		}
		records = append(records, *foto)
	}
	return records, nil
}

func (u *produkUsecase) cleanupSavedFiles(urls []string) {
	if u.fileStorage == nil {
		return
	}
	for _, urlPath := range urls {
		_ = u.fileStorage.Remove(urlPath)
	}
}

func validateProdukRequest(req models.ProdukRequest) (models.ProdukRequest, error) {
	cleaned := models.ProdukRequest{
		KategoriID: req.KategoriID,
		NamaProduk: strings.TrimSpace(req.NamaProduk),
		Harga:      req.Harga,
		Stok:       req.Stok,
		Deskripsi:  req.Deskripsi,
	}

	fields := make(map[string]string)
	if cleaned.KategoriID <= 0 {
		fields["kategori_id"] = "kategori_id must be a positive integer"
	}
	if cleaned.NamaProduk == "" {
		fields["nama_produk"] = "nama_produk is required"
	}
	if cleaned.Harga < 0 {
		fields["harga"] = "harga must be non-negative"
	}
	if cleaned.Stok < 0 {
		fields["stok"] = "stok must be non-negative"
	}

	if len(fields) > 0 {
		return models.ProdukRequest{}, &ValidationError{Fields: fields}
	}
	return cleaned, nil
}
