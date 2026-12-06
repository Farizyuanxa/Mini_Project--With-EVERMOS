package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"evermos-api/internal/middleware"
	"evermos-api/internal/models"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/utils"
)

const maxMultipartRequestBody int64 = 20 << 20

// ProdukHandler handles HTTP requests for products and multi-file photo uploads.
type ProdukHandler struct {
	usecase usecase.ProdukUsecase
}

// NewProdukHandler constructs a ProdukHandler.
func NewProdukHandler(uc usecase.ProdukUsecase) *ProdukHandler {
	return &ProdukHandler{usecase: uc}
}

// List handles GET /produk with pagination and filtering (public).
func (h *ProdukHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseProdukFilterQuery(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid query parameter", err.Error())
		return
	}

	res, err := h.usecase.List(r.Context(), filter)
	if err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "produk list retrieved", res)
}

// GetByID handles GET /produk/{id} (public).
func (h *ProdukHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid produk id", "id must be a positive integer")
		return
	}

	detail, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "produk retrieved", detail)
}

// Create handles POST /produk (JSON or multipart/form-data, authenticated store).
func (h *ProdukHandler) Create(w http.ResponseWriter, r *http.Request) {
	tokoID, ok := middleware.GetTokoID(r.Context())
	if !ok || tokoID <= 0 {
		utils.WriteError(w, http.StatusForbidden, "forbidden", "authenticated store is required")
		return
	}

	req, photos, closers, err := parseProdukPayloadAndPhotos(w, r)
	defer closeFiles(closers)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	created, err := h.usecase.Create(r.Context(), tokoID, req, photos)
	if err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusCreated, "produk created", created)
}

// Update handles PUT /produk/{id} (JSON or multipart/form-data, Anti-IDOR).
func (h *ProdukHandler) Update(w http.ResponseWriter, r *http.Request) {
	tokoID, ok := middleware.GetTokoID(r.Context())
	if !ok || tokoID <= 0 {
		utils.WriteError(w, http.StatusForbidden, "forbidden", "authenticated store is required")
		return
	}

	produkID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid produk id", "id must be a positive integer")
		return
	}

	req, photos, closers, err := parseProdukPayloadAndPhotos(w, r)
	defer closeFiles(closers)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	updated, err := h.usecase.Update(r.Context(), tokoID, produkID, req, photos)
	if err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "produk updated", updated)
}

// Delete handles DELETE /produk/{id} (Anti-IDOR).
func (h *ProdukHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tokoID, ok := middleware.GetTokoID(r.Context())
	if !ok || tokoID <= 0 {
		utils.WriteError(w, http.StatusForbidden, "forbidden", "authenticated store is required")
		return
	}

	produkID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid produk id", "id must be a positive integer")
		return
	}

	if err := h.usecase.Delete(r.Context(), tokoID, produkID); err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, "produk deleted", nil)
}

// UploadPhotos handles POST /produk/{id}/foto (multi-file multipart upload, Anti-IDOR).
func (h *ProdukHandler) UploadPhotos(w http.ResponseWriter, r *http.Request) {
	tokoID, ok := middleware.GetTokoID(r.Context())
	if !ok || tokoID <= 0 {
		utils.WriteError(w, http.StatusForbidden, "forbidden", "authenticated store is required")
		return
	}

	produkID, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid produk id", "id must be a positive integer")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxMultipartRequestBody)
	defer r.Body.Close()

	if err := r.ParseMultipartForm(maxMultipartRequestBody); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid multipart form", "request must be valid multipart/form-data within 20MB total limit")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	photos, closers, err := extractUploadedPhotos(r)
	defer closeFiles(closers)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid uploaded files", err.Error())
		return
	}

	created, err := h.usecase.UploadPhotos(r.Context(), tokoID, produkID, photos)
	if err != nil {
		handleProdukError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusCreated, "produk photos uploaded", created)
}

func parseProdukFilterQuery(r *http.Request) (models.ProdukFilter, error) {
	q := r.URL.Query()
	filter := models.ProdukFilter{
		Page:       1,
		Limit:      10,
		NamaProduk: strings.TrimSpace(q.Get("nama_produk")),
	}

	if rawPage := strings.TrimSpace(q.Get("page")); rawPage != "" {
		page, err := strconv.Atoi(rawPage)
		if err != nil || page <= 0 {
			return filter, errors.New("page must be a positive integer")
		}
		filter.Page = page
	}

	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit <= 0 {
			return filter, errors.New("limit must be a positive integer")
		}
		filter.Limit = limit
	}

	rawCategory := strings.TrimSpace(q.Get("category_id"))
	if rawCategory == "" {
		rawCategory = strings.TrimSpace(q.Get("kategori_id"))
	}
	if rawCategory != "" {
		catID, err := strconv.Atoi(rawCategory)
		if err != nil || catID <= 0 {
			return filter, errors.New("category_id must be a positive integer")
		}
		filter.CategoryID = &catID
	}

	if rawToko := strings.TrimSpace(q.Get("toko_id")); rawToko != "" {
		tokoID, err := strconv.Atoi(rawToko)
		if err != nil || tokoID <= 0 {
			return filter, errors.New("toko_id must be a positive integer")
		}
		filter.TokoID = &tokoID
	}

	if rawMin := strings.TrimSpace(q.Get("min_harga")); rawMin != "" {
		minHarga, err := strconv.ParseFloat(rawMin, 64)
		if err != nil || minHarga < 0 {
			return filter, errors.New("min_harga must be a non-negative number")
		}
		filter.MinHarga = &minHarga
	}

	if rawMax := strings.TrimSpace(q.Get("max_harga")); rawMax != "" {
		maxHarga, err := strconv.ParseFloat(rawMax, 64)
		if err != nil || maxHarga < 0 {
			return filter, errors.New("max_harga must be a non-negative number")
		}
		filter.MaxHarga = &maxHarga
	}

	return filter, nil
}

func parseProdukPayloadAndPhotos(w http.ResponseWriter, r *http.Request) (models.ProdukRequest, []utils.UploadedFile, []io.Closer, error) {
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxMultipartRequestBody)
		defer r.Body.Close()

		if err := r.ParseMultipartForm(maxMultipartRequestBody); err != nil {
			return models.ProdukRequest{}, nil, nil, errors.New("request must be valid multipart/form-data within 20MB total limit")
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}

		var req models.ProdukRequest
		if rawCat := strings.TrimSpace(r.FormValue("kategori_id")); rawCat != "" {
			catID, err := strconv.Atoi(rawCat)
			if err != nil {
				return models.ProdukRequest{}, nil, nil, errors.New("kategori_id must be an integer")
			}
			req.KategoriID = catID
		}
		req.NamaProduk = r.FormValue("nama_produk")
		if rawHarga := strings.TrimSpace(r.FormValue("harga")); rawHarga != "" {
			harga, err := strconv.ParseFloat(rawHarga, 64)
			if err != nil {
				return models.ProdukRequest{}, nil, nil, errors.New("harga must be a number")
			}
			req.Harga = harga
		}
		if rawStok := strings.TrimSpace(r.FormValue("stok")); rawStok != "" {
			stok, err := strconv.Atoi(rawStok)
			if err != nil {
				return models.ProdukRequest{}, nil, nil, errors.New("stok must be an integer")
			}
			req.Stok = stok
		}
		if r.MultipartForm != nil {
			if vals, exists := r.MultipartForm.Value["deskripsi"]; exists && len(vals) > 0 {
				desc := vals[0]
				req.Deskripsi = &desc
			}
		}

		photos, closers, err := extractUploadedPhotos(r)
		if err != nil {
			return models.ProdukRequest{}, nil, closers, err
		}
		return req, photos, closers, nil
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req models.ProdukRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return models.ProdukRequest{}, nil, nil, errors.New("request body must be valid JSON")
	}
	return req, nil, nil, nil
}

func extractUploadedPhotos(r *http.Request) ([]utils.UploadedFile, []io.Closer, error) {
	if r.MultipartForm == nil {
		return nil, nil, nil
	}

	var (
		photos  []utils.UploadedFile
		closers []io.Closer
	)
	for _, fieldName := range []string{"fotos", "foto", "photos", "files"} {
		headers := r.MultipartForm.File[fieldName]
		for _, fh := range headers {
			f, err := fh.Open()
			if err != nil {
				return nil, closers, errors.New("failed to read uploaded file")
			}
			closers = append(closers, f)
			photos = append(photos, utils.UploadedFile{
				Filename: fh.Filename,
				Size:     fh.Size,
				Content:  f,
			})
		}
	}
	return photos, closers, nil
}

func closeFiles(closers []io.Closer) {
	for _, c := range closers {
		if c != nil {
			_ = c.Close()
		}
	}
}

func handleProdukError(w http.ResponseWriter, err error) {
	var valErr *usecase.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.WriteError(w, http.StatusBadRequest, "validation failed", valErr.Fields)
	case errors.Is(err, usecase.ErrInvalidKategori),
		errors.Is(err, usecase.ErrNoPhotosProvided),
		errors.Is(err, utils.ErrInvalidFileExtension),
		errors.Is(err, utils.ErrFileTooLarge),
		errors.Is(err, utils.ErrEmptyFile):
		utils.WriteError(w, http.StatusBadRequest, "bad request", err.Error())
	case errors.Is(err, usecase.ErrStoreRequired):
		utils.WriteError(w, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, usecase.ErrProdukNotFound):
		utils.WriteError(w, http.StatusNotFound, "not found", err.Error())
	case errors.Is(err, repository.ErrDBNotConfigured):
		utils.WriteError(w, http.StatusServiceUnavailable, "service unavailable", "database is not configured")
	default:
		utils.WriteError(w, http.StatusInternalServerError, "internal server error", "an unexpected error occurred")
	}
}
