// Package main adalah entrypoint API backend konversi mata uang.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/docs"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/cache"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/config"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/database"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/handler"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/provider"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/repository"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/service"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/storage"
	"github.com/gin-gonic/gin"
)

// @title           Konversi Uang API
// @version         1.0
// @description     Backend konversi mata uang: cache Redis, riwayat PostgreSQL, dan upload file ke S3/MinIO.
// @host            localhost:8080
// @BasePath        /
// @schemes         http https
func main() {
	cfg := config.Load()
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	docs.SwaggerInfo.Host = cfg.SwaggerHost

	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := db.AutoMigrate(&model.Conversion{}); err != nil {
		log.Fatalf("migrasi tabel: %v", err)
	}

	cacheClient, err := cache.New(cfg)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer cacheClient.Close()

	storageClient, err := storage.New(cfg)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	if storageClient != nil {
		bucketCtx, cancelBucket := context.WithTimeout(context.Background(), 10*time.Second)
		if err := storageClient.EnsureBucket(bucketCtx); err != nil {
			log.Printf("peringatan: gagal menyiapkan bucket %s: %v", cfg.S3Bucket, err)
		}
		cancelBucket()
	}

	svc := service.New(
		provider.New(cfg.RateAPIURL),
		cacheClient,
		repository.New(db),
	)
	h := handler.New(svc, storageClient, cacheClient, db, cfg.MaxUploadMB*1024*1024)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	h.Register(router)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("API jalan di :%s (mode=%s)", cfg.AppPort, cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		log.Fatalf("server: %v", err)
	case <-ctx.Done():
		log.Println("shutdown diterima, menutup server...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown server: %v", err)
	}
}
