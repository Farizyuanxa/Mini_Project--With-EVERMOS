# PBI Backend Developer Evermos - REST API

RESTful API e-commerce berbasis **Golang** dan **MySQL 8.0** yang dibangun dengan pendekatan **Clean Architecture** untuk proyek Project-Based Internship (PBI) Backend Developer Evermos.

---

## Teknologi & Arsitektur

- **Bahasa & Runtime**: Go 1.24 (`net/http` standard library router & `database/sql`)
- **Database**: MySQL 8.0 (`InnoDB`, `utf8mb4`) dengan driver [`github.com/go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql)
- **Autentikasi & Otorisasi**: JSON Web Token (JWT HS256) menggunakan [`github.com/golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt) dengan klaim `user_id`, `is_admin`, dan `toko_id`
- **Integrasi Eksternal**: API Wilayah Indonesia [EMSIFA](https://www.emsifa.com/api-wilayah-indonesia/) untuk validasi provinsi dan kota/kabupaten
- **Keamanan & Keandalan**:
  - Password hashing PBKDF2-HMAC-SHA256 dengan random salt
  - Pengamanan **Anti-IDOR** pada level SQL query (`WHERE id = ? AND user_id = ?` / `WHERE id = ? AND toko_id = ?`)
  - Transaksi database atomik (`BeginTx` / `Commit` / `Rollback`) pada registrasi user+toko dan proses checkout
  - Validasi upload multi-file foto produk (`.jpg`, `.jpeg`, `.png`, `.webp`, maksimal `2MB` per file)

### Struktur Proyek (Clean Architecture)

```text
.
├── cmd/api/                 # Entry point aplikasi (main.go)
├── internal/
│   ├── delivery/http/       # HTTP handlers & routing
│   ├── middleware/          # JWT, Admin RBAC, dan panic recovery middleware
│   ├── models/              # Entity database & DTO request/response
│   ├── repository/          # Query MySQL & transaction manager
│   └── usecase/             # Business logic & validasi
├── pkg/
│   ├── emsifa/              # External HTTP client API Wilayah EMSIFA
│   └── utils/               # JSON response, password hashing, JWT, dan local file upload
└── schema.sql               # DDL MySQL 8.0 untuk seluruh tabel
```

---

## Cara Menjalankan Aplikasi

### 1. Prasyarat
- Go **1.24** atau lebih baru
- MySQL **8.0** atau lebih baru

### 2. Setup Database MySQL & Import `schema.sql`

Buat database baru di MySQL lalu import file [`schema.sql`](./schema.sql):

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS evermos_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p evermos_db < schema.sql
```

### 3. Konfigurasi Environment Variables

Aplikasi membaca konfigurasi dari environment variables:

| Variable | Keterangan | Default |
| :--- | :--- | :--- |
| `PORT` | Port HTTP server | `8080` |
| `JWT_SECRET` | Secret key untuk signing & validasi JWT | `evermos-dev-secret-change-me` |
| `DB_DSN` | Full MySQL DSN (opsional, menimpa `DB_*` di bawah) | - |
| `DB_HOST` | Host server MySQL | `127.0.0.1` |
| `DB_PORT` | Port server MySQL | `3306` |
| `DB_USER` | Username MySQL | `root` |
| `DB_PASS` | Password MySQL | - |
| `DB_NAME` | Nama database (wajib diisi jika `DB_DSN` kosong agar DB aktif) | - |
| `UPLOAD_DIR` | Direktori penyimpanan foto produk | `./uploads` |
| `EMSIFA_BASE_URL` | Base URL API Wilayah EMSIFA | `https://www.emsifa.com/api-wilayah-indonesia/api` |

Contoh konfigurasi shell:

```bash
export PORT=8080
export JWT_SECRET="ganti-dengan-secret-key-aman"
export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_USER=root
export DB_PASS="password_mysql_anda"
export DB_NAME=evermos_db
```

### 4. Menjalankan, Build, dan Pengujian

Jalankan aplikasi langsung:

```bash
go run ./cmd/api
```

Build binary executable:

```bash
go build -o bin/evermos-api ./cmd/api
./bin/evermos-api
```

Jalankan static analysis dan seluruh unit test:

```bash
go vet ./...
go test -v ./...
```

---

## Daftar Endpoint API

Semua endpoint terproteksi memerlukan header `Authorization: Bearer <token>`.

### Health Check
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Memeriksa status layanan dan konektivitas database |

### Authentication
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/auth/register` | Public | Registrasi akun user baru dan pembuatan `toko` default secara atomik |
| `POST` | `/auth/login` | Public | Login menggunakan `email` atau `no_telp` + `kata_sandi`, mengembalikan JWT token |

### User Profile
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/user/profile` | JWT | Menampilkan profil user yang sedang login beserta detail tokonya |
| `PUT` | `/user/profile` | JWT | Mengubah `nama`, `email`, atau `no_telp` user yang sedang login |

### Wilayah Indonesia (EMSIFA Proxy)
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/wilayah/provinsi` | Public | Mengambil daftar provinsi dari EMSIFA |
| `GET` | `/wilayah/kota/{provinsi_id}` | Public | Mengambil daftar kota/kabupaten berdasarkan `provinsi_id` |

### Alamat
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/alamat` | JWT | Menampilkan daftar alamat milik user yang sedang login |
| `GET` | `/alamat/{id}` | JWT | Menampilkan detail 1 alamat milik user (Anti-IDOR) |
| `POST` | `/alamat` | JWT | Menambah alamat baru dengan validasi wilayah EMSIFA otomatis |
| `PUT` | `/alamat/{id}` | JWT | Mengubah alamat milik user (Anti-IDOR) |
| `DELETE` | `/alamat/{id}` | JWT | Menghapus alamat milik user (Anti-IDOR) |

### Kategori
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/kategori` | Public | Menampilkan seluruh daftar kategori produk |
| `GET` | `/kategori/{id}` | Public | Menampilkan detail kategori berdasarkan ID |
| `POST` | `/kategori` | JWT + Admin | Membuat kategori baru (`is_admin = true`) |
| `PUT` | `/kategori/{id}` | JWT + Admin | Mengubah nama kategori (`is_admin = true`) |
| `DELETE` | `/kategori/{id}` | JWT + Admin | Menghapus kategori (`is_admin = true`) |

### Produk & Upload Foto
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/produk` | Public | Daftar produk dengan pagination (`page`, `limit`) & filter (`nama_produk`, `category_id`, `toko_id`, `min_harga`, `max_harga`) |
| `GET` | `/produk/{id}` | Public | Menampilkan detail produk beserta daftar `foto_produk` |
| `POST` | `/produk` | JWT | Menambah produk ke toko milik user (mendukung JSON & `multipart/form-data`) |
| `PUT` | `/produk/{id}` | JWT | Mengubah produk milik toko user (Anti-IDOR, mendukung JSON & `multipart/form-data`) |
| `DELETE` | `/produk/{id}` | JWT | Menghapus produk milik toko user (Anti-IDOR) |
| `POST` | `/produk/{id}/foto` | JWT | Upload multi-file foto produk (`.jpg`, `.jpeg`, `.png`, `.webp`, maks `2MB`/file, Anti-IDOR) |

### Transaksi
| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/transaksi` | JWT | Checkout atomik (validasi alamat, lock & potong stok, snapshot `log_produk`, buat `transaksi` & `detail_transaksi`) |
| `GET` | `/transaksi` | JWT | Menampilkan daftar riwayat transaksi milik user yang sedang login |
| `GET` | `/transaksi/{id}` | JWT | Menampilkan detail transaksi beserta item `log_produk` milik user (Anti-IDOR) |
