package models

import "time"

// User represents a registered user account in the users table.
type User struct {
	ID        int       `json:"id" db:"id"`
	Nama      string    `json:"nama" db:"nama"`
	Email     string    `json:"email" db:"email"`
	NoTelp    string    `json:"no_telp" db:"no_telp"`
	KataSandi string    `json:"-" db:"kata_sandi"`
	IsAdmin   bool      `json:"is_admin" db:"is_admin"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Toko represents a merchant store owned by a user in the toko table.
type Toko struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	NamaToko  string    `json:"nama_toko" db:"nama_toko"`
	URLFoto   *string   `json:"url_foto" db:"url_foto"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Alamat represents a user's shipping address in the alamat table.
type Alamat struct {
	ID             int       `json:"id" db:"id"`
	UserID         int       `json:"user_id" db:"user_id"`
	JudulAlamat    string    `json:"judul_alamat" db:"judul_alamat"`
	NamaPenerima   string    `json:"nama_penerima" db:"nama_penerima"`
	NoTelpPenerima string    `json:"no_telp_penerima" db:"no_telp_penerima"`
	DetailAlamat   string    `json:"detail_alamat" db:"detail_alamat"`
	IDProvinsi     string    `json:"id_provinsi" db:"id_provinsi"`
	NamaProvinsi   string    `json:"nama_provinsi" db:"nama_provinsi"`
	IDKota         string    `json:"id_kota" db:"id_kota"`
	NamaKota       string    `json:"nama_kota" db:"nama_kota"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// Kategori represents a product category in the kategori table.
type Kategori struct {
	ID           int       `json:"id" db:"id"`
	NamaKategori string    `json:"nama_kategori" db:"nama_kategori"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Produk represents a product listing in the produk table.
type Produk struct {
	ID         int       `json:"id" db:"id"`
	TokoID     int       `json:"toko_id" db:"toko_id"`
	KategoriID int       `json:"kategori_id" db:"kategori_id"`
	NamaProduk string    `json:"nama_produk" db:"nama_produk"`
	Harga      float64   `json:"harga" db:"harga"`
	Stok       int       `json:"stok" db:"stok"`
	Deskripsi  *string   `json:"deskripsi" db:"deskripsi"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// FotoProduk represents an image attached to a product in the foto_produk table.
type FotoProduk struct {
	ID        int       `json:"id" db:"id"`
	ProdukID  int       `json:"produk_id" db:"produk_id"`
	URLFoto   string    `json:"url_foto" db:"url_foto"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// LogProduk represents an immutable product snapshot stored in the log_produk table.
type LogProduk struct {
	ID         int       `json:"id" db:"id"`
	ProdukID   int       `json:"produk_id" db:"produk_id"`
	TokoID     int       `json:"toko_id" db:"toko_id"`
	KategoriID int       `json:"kategori_id" db:"kategori_id"`
	NamaProduk string    `json:"nama_produk" db:"nama_produk"`
	Harga      float64   `json:"harga" db:"harga"`
	Deskripsi  *string   `json:"deskripsi" db:"deskripsi"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Transaksi represents a purchase order header in the transaksi table.
type Transaksi struct {
	ID          int       `json:"id" db:"id"`
	UserID      int       `json:"user_id" db:"user_id"`
	AlamatID    int       `json:"alamat_id" db:"alamat_id"`
	TotalHarga  float64   `json:"total_harga" db:"total_harga"`
	HargaDoku   float64   `json:"harga_doku" db:"harga_doku"`
	KodeInvoice string    `json:"kode_invoice" db:"kode_invoice"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// DetailTransaksi represents a line item within a transaction in the detail_transaksi table.
type DetailTransaksi struct {
	ID          int       `json:"id" db:"id"`
	TransaksiID int       `json:"transaksi_id" db:"transaksi_id"`
	LogProdukID int       `json:"log_produk_id" db:"log_produk_id"`
	TokoID      int       `json:"toko_id" db:"toko_id"`
	Kuantitas   int       `json:"kuantitas" db:"kuantitas"`
	HargaTotal  float64   `json:"harga_total" db:"harga_total"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
