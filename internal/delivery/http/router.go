package http

import (
	"net/http"

	"evermos-api/internal/middleware"
	"evermos-api/pkg/utils"
)

// RouterConfig bundles all HTTP handlers and middleware dependencies for NewRouter.
type RouterConfig struct {
	JWTManager       *utils.JWTManager
	HealthHandler    *HealthHandler
	AuthHandler      *AuthHandler
	UserHandler      *UserHandler
	AlamatHandler    *AlamatHandler
	WilayahHandler   *WilayahHandler
	KategoriHandler  *KategoriHandler
	ProdukHandler    *ProdukHandler
	TransaksiHandler *TransaksiHandler
}

// NewRouter configures all HTTP routes and global middleware.
func NewRouter(cfg RouterConfig) http.Handler {
	mux := http.NewServeMux()
	jwtAuth := middleware.JWTMiddleware(cfg.JWTManager)

	if cfg.HealthHandler != nil {
		mux.HandleFunc("GET /health", cfg.HealthHandler.Check)
	}

	if cfg.AuthHandler != nil {
		mux.HandleFunc("POST /auth/register", cfg.AuthHandler.Register)
		mux.HandleFunc("POST /auth/login", cfg.AuthHandler.Login)
	}

	if cfg.WilayahHandler != nil {
		mux.HandleFunc("GET /wilayah/provinsi", cfg.WilayahHandler.GetProvinces)
		mux.HandleFunc("GET /wilayah/kota/{provinsi_id}", cfg.WilayahHandler.GetRegencies)
	}

	if cfg.UserHandler != nil {
		mux.Handle("GET /user/profile", jwtAuth(http.HandlerFunc(cfg.UserHandler.GetProfile)))
		mux.Handle("PUT /user/profile", jwtAuth(http.HandlerFunc(cfg.UserHandler.UpdateProfile)))
	}

	if cfg.AlamatHandler != nil {
		mux.Handle("GET /alamat", jwtAuth(http.HandlerFunc(cfg.AlamatHandler.List)))
		mux.Handle("POST /alamat", jwtAuth(http.HandlerFunc(cfg.AlamatHandler.Create)))
		mux.Handle("GET /alamat/{id}", jwtAuth(http.HandlerFunc(cfg.AlamatHandler.GetByID)))
		mux.Handle("PUT /alamat/{id}", jwtAuth(http.HandlerFunc(cfg.AlamatHandler.Update)))
		mux.Handle("DELETE /alamat/{id}", jwtAuth(http.HandlerFunc(cfg.AlamatHandler.Delete)))
	}

	if cfg.KategoriHandler != nil {
		mux.HandleFunc("GET /kategori", cfg.KategoriHandler.List)
		mux.HandleFunc("GET /kategori/{id}", cfg.KategoriHandler.GetByID)
		mux.Handle("POST /kategori", jwtAuth(middleware.AdminOnlyMiddleware(http.HandlerFunc(cfg.KategoriHandler.Create))))
		mux.Handle("PUT /kategori/{id}", jwtAuth(middleware.AdminOnlyMiddleware(http.HandlerFunc(cfg.KategoriHandler.Update))))
		mux.Handle("DELETE /kategori/{id}", jwtAuth(middleware.AdminOnlyMiddleware(http.HandlerFunc(cfg.KategoriHandler.Delete))))
	}

	if cfg.ProdukHandler != nil {
		mux.HandleFunc("GET /produk", cfg.ProdukHandler.List)
		mux.HandleFunc("GET /produk/{id}", cfg.ProdukHandler.GetByID)
		mux.Handle("POST /produk", jwtAuth(http.HandlerFunc(cfg.ProdukHandler.Create)))
		mux.Handle("PUT /produk/{id}", jwtAuth(http.HandlerFunc(cfg.ProdukHandler.Update)))
		mux.Handle("DELETE /produk/{id}", jwtAuth(http.HandlerFunc(cfg.ProdukHandler.Delete)))
		mux.Handle("POST /produk/{id}/foto", jwtAuth(http.HandlerFunc(cfg.ProdukHandler.UploadPhotos)))
	}

	if cfg.TransaksiHandler != nil {
		mux.Handle("POST /transaksi", jwtAuth(http.HandlerFunc(cfg.TransaksiHandler.Checkout)))
		mux.Handle("GET /transaksi", jwtAuth(http.HandlerFunc(cfg.TransaksiHandler.List)))
		mux.Handle("GET /transaksi/{id}", jwtAuth(http.HandlerFunc(cfg.TransaksiHandler.GetByID)))
	}

	return middleware.RecoveryMiddleware(mux)
}
