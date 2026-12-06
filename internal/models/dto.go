package models

import "strings"

// HealthResponse represents the payload returned by GET /health.
type HealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Database  string `json:"database"`
	Timestamp string `json:"timestamp"`
}

// PaginationMeta holds pagination metadata for list responses.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

// RegisterRequest represents the payload for POST /auth/register.
type RegisterRequest struct {
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	NoTelp    string `json:"no_telp"`
	KataSandi string `json:"kata_sandi"`
}

// RegisterResponse represents the created user and store returned after registration.
type RegisterResponse struct {
	User User `json:"user"`
	Toko Toko `json:"toko"`
}

// LoginRequest represents the payload for POST /auth/login.
// Clients may provide email, no_telp, or identifier alongside kata_sandi.
type LoginRequest struct {
	Email      string `json:"email"`
	NoTelp     string `json:"no_telp"`
	Identifier string `json:"identifier"`
	KataSandi  string `json:"kata_sandi"`
}

// LoginIdentifier returns the first non-empty trimmed identifier from Identifier, Email, or NoTelp.
func (r LoginRequest) LoginIdentifier() string {
	for _, candidate := range []string{r.Identifier, r.Email, r.NoTelp} {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// LoginResponse represents the authenticated session payload returned by POST /auth/login.
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
	Toko  *Toko  `json:"toko,omitempty"`
}

// UserProfileResponse represents the user profile and owned store returned by /user/profile.
type UserProfileResponse struct {
	User User  `json:"user"`
	Toko *Toko `json:"toko,omitempty"`
}

// UpdateProfileRequest represents the payload for PUT /user/profile.
type UpdateProfileRequest struct {
	Nama   string `json:"nama"`
	Email  string `json:"email"`
	NoTelp string `json:"no_telp"`
}

// AlamatRequest represents the payload for POST /alamat and PUT /alamat/{id}.
type AlamatRequest struct {
	JudulAlamat    string `json:"judul_alamat"`
	NamaPenerima   string `json:"nama_penerima"`
	NoTelpPenerima string `json:"no_telp_penerima"`
	DetailAlamat   string `json:"detail_alamat"`
	IDProvinsi     string `json:"id_provinsi"`
	IDKota         string `json:"id_kota"`
}

// KategoriRequest represents the payload for POST /kategori and PUT /kategori/{id}.
type KategoriRequest struct {
	NamaKategori string `json:"nama_kategori"`
}

// ProdukRequest represents the payload for POST /produk and PUT /produk/{id}.
type ProdukRequest struct {
	KategoriID int     `json:"kategori_id"`
	NamaProduk string  `json:"nama_produk"`
	Harga      float64 `json:"harga"`
	Stok       int     `json:"stok"`
	Deskripsi  *string `json:"deskripsi"`
}

// ProdukFilter holds query parameters for filtering and paginating GET /produk.
type ProdukFilter struct {
	Page       int
	Limit      int
	NamaProduk string
	CategoryID *int
	TokoID     *int
	MinHarga   *float64
	MaxHarga   *float64
}

// ProdukPaginationMeta holds pagination metadata returned by GET /produk.
type ProdukPaginationMeta struct {
	TotalData   int64 `json:"total_data"`
	TotalPage   int   `json:"total_page"`
	CurrentPage int   `json:"current_page"`
	Limit       int   `json:"limit"`
}

// ProdukListResponse represents the paginated list response for GET /produk.
type ProdukListResponse struct {
	Items      []Produk             `json:"items"`
	Pagination ProdukPaginationMeta `json:"pagination"`
}

// ProdukDetailResponse represents a single product together with its attached photos.
type ProdukDetailResponse struct {
	Produk
	FotoProduk []FotoProduk `json:"foto_produk"`
}

// TransaksiItemRequest represents a single line item in a checkout request.
type TransaksiItemRequest struct {
	ProdukID  int `json:"produk_id"`
	Kuantitas int `json:"kuantitas"`
}

// CheckoutRequest represents the payload for POST /transaksi.
type CheckoutRequest struct {
	AlamatID int                    `json:"alamat_id"`
	Items    []TransaksiItemRequest `json:"items"`
}

// DetailTransaksiItemResponse combines detail_transaksi with its snapshotted log_produk.
type DetailTransaksiItemResponse struct {
	DetailTransaksi
	LogProduk LogProduk `json:"log_produk"`
}

// TransaksiDetailResponse represents a transaction header with its line items.
type TransaksiDetailResponse struct {
	Transaksi
	Items []DetailTransaksiItemResponse `json:"items"`
}
