-- Evermos PBI Backend Developer - MySQL 8.0 Database Schema

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    no_telp VARCHAR(20) NOT NULL UNIQUE,
    kata_sandi VARCHAR(255) NOT NULL,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS toko (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL UNIQUE,
    nama_toko VARCHAR(255) NOT NULL,
    url_foto VARCHAR(500) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_toko_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS alamat (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    judul_alamat VARCHAR(255) NOT NULL,
    nama_penerima VARCHAR(255) NOT NULL,
    no_telp_penerima VARCHAR(20) NOT NULL,
    detail_alamat TEXT NOT NULL,
    id_provinsi VARCHAR(20) NOT NULL,
    nama_provinsi VARCHAR(100) NOT NULL,
    id_kota VARCHAR(20) NOT NULL,
    nama_kota VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_alamat_user_id (user_id),
    CONSTRAINT fk_alamat_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS kategori (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama_kategori VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS produk (
    id INT AUTO_INCREMENT PRIMARY KEY,
    toko_id INT NOT NULL,
    kategori_id INT NOT NULL,
    nama_produk VARCHAR(255) NOT NULL,
    harga DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    stok INT NOT NULL DEFAULT 0,
    deskripsi TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT chk_produk_harga CHECK (harga >= 0),
    CONSTRAINT chk_produk_stok CHECK (stok >= 0),
    INDEX idx_produk_toko_id (toko_id),
    INDEX idx_produk_kategori_id (kategori_id),
    CONSTRAINT fk_produk_toko FOREIGN KEY (toko_id) REFERENCES toko(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_produk_kategori FOREIGN KEY (kategori_id) REFERENCES kategori(id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS foto_produk (
    id INT AUTO_INCREMENT PRIMARY KEY,
    produk_id INT NOT NULL,
    url_foto VARCHAR(500) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_foto_produk_produk_id (produk_id),
    CONSTRAINT fk_foto_produk_produk FOREIGN KEY (produk_id) REFERENCES produk(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS log_produk (
    id INT AUTO_INCREMENT PRIMARY KEY,
    produk_id INT NOT NULL,
    toko_id INT NOT NULL,
    kategori_id INT NOT NULL,
    nama_produk VARCHAR(255) NOT NULL,
    harga DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    deskripsi TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_log_produk_produk_id (produk_id),
    INDEX idx_log_produk_toko_id (toko_id),
    INDEX idx_log_produk_kategori_id (kategori_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS transaksi (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    alamat_id INT NOT NULL,
    total_harga DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    harga_doku DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    kode_invoice VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_transaksi_user_id (user_id),
    INDEX idx_transaksi_alamat_id (alamat_id),
    CONSTRAINT fk_transaksi_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_transaksi_alamat FOREIGN KEY (alamat_id) REFERENCES alamat(id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS detail_transaksi (
    id INT AUTO_INCREMENT PRIMARY KEY,
    transaksi_id INT NOT NULL,
    log_produk_id INT NOT NULL,
    toko_id INT NOT NULL,
    kuantitas INT NOT NULL,
    harga_total DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_detail_transaksi_kuantitas CHECK (kuantitas > 0),
    CONSTRAINT chk_detail_transaksi_harga_total CHECK (harga_total >= 0),
    INDEX idx_detail_transaksi_transaksi_id (transaksi_id),
    INDEX idx_detail_transaksi_log_produk_id (log_produk_id),
    INDEX idx_detail_transaksi_toko_id (toko_id),
    CONSTRAINT fk_detail_transaksi_transaksi FOREIGN KEY (transaksi_id) REFERENCES transaksi(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_detail_transaksi_log_produk FOREIGN KEY (log_produk_id) REFERENCES log_produk(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_detail_transaksi_toko FOREIGN KEY (toko_id) REFERENCES toko(id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
