package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	deliveryhttp "evermos-api/internal/delivery/http"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/emsifa"
	"evermos-api/pkg/utils"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := openMySQLFromEnv()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	if db != nil {
		defer db.Close()
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "evermos-dev-secret-change-me"
		log.Println("warning: JWT_SECRET not set, using development fallback secret")
	}

	jwtManager := utils.NewJWTManager(jwtSecret, 24*time.Hour)
	emsifaClient := emsifa.NewHTTPClient(os.Getenv("EMSIFA_BASE_URL"), nil)
	fileStorage := utils.NewLocalFileStorage(os.Getenv("UPLOAD_DIR"))

	healthRepo := repository.NewMySQLHealthRepository(db)
	userRepo := repository.NewMySQLUserRepository(db)
	tokoRepo := repository.NewMySQLTokoRepository(db)
	alamatRepo := repository.NewMySQLAlamatRepository(db)
	kategoriRepo := repository.NewMySQLKategoriRepository(db)
	produkRepo := repository.NewMySQLProdukRepository(db)
	transaksiRepo := repository.NewMySQLTransaksiRepository(db)
	txManager := repository.NewMySQLTransactor(db)

	healthUC := usecase.NewHealthUsecase(healthRepo)
	authUC := usecase.NewAuthUsecase(userRepo, tokoRepo, txManager, jwtManager)
	userUC := usecase.NewUserUsecase(userRepo, tokoRepo)
	alamatUC := usecase.NewAlamatUsecase(alamatRepo, emsifaClient)
	kategoriUC := usecase.NewKategoriUsecase(kategoriRepo)
	produkUC := usecase.NewProdukUsecase(produkRepo, kategoriRepo, fileStorage)
	transaksiUC := usecase.NewTransaksiUsecase(transaksiRepo, txManager)

	healthHandler := deliveryhttp.NewHealthHandler(healthUC)
	authHandler := deliveryhttp.NewAuthHandler(authUC)
	userHandler := deliveryhttp.NewUserHandler(userUC)
	alamatHandler := deliveryhttp.NewAlamatHandler(alamatUC)
	wilayahHandler := deliveryhttp.NewWilayahHandler(emsifaClient)
	kategoriHandler := deliveryhttp.NewKategoriHandler(kategoriUC)
	produkHandler := deliveryhttp.NewProdukHandler(produkUC)
	transaksiHandler := deliveryhttp.NewTransaksiHandler(transaksiUC)

	router := deliveryhttp.NewRouter(deliveryhttp.RouterConfig{
		JWTManager:       jwtManager,
		HealthHandler:    healthHandler,
		AuthHandler:      authHandler,
		UserHandler:      userHandler,
		AlamatHandler:    alamatHandler,
		WilayahHandler:   wilayahHandler,
		KategoriHandler:  kategoriHandler,
		ProdukHandler:    produkHandler,
		TransaksiHandler: transaksiHandler,
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("evermos-api listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("server error: %v", err)
		}
	case sig := <-quit:
		log.Printf("received signal %s, shutting down gracefully", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Fatalf("graceful shutdown failed: %v", err)
		}
	}
}

func openMySQLFromEnv() (*sql.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dbName := os.Getenv("DB_NAME")
		if dbName == "" {
			return nil, nil
		}
		dbUser := getEnvOrDefault("DB_USER", "root")
		dbPass := os.Getenv("DB_PASS")
		dbHost := getEnvOrDefault("DB_HOST", "127.0.0.1")
		dbPort := getEnvOrDefault("DB_PORT", "3306")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=UTC", dbUser, dbPass, dbHost, dbPort, dbName)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
