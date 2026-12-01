package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// @title           Konversi Uang API
// @version         1.0
// @description     Backend konversi mata uang: cache Redis, riwayat PostgreSQL, export CSV ke S3.
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https
func main() {
	cfg := LoadConfig()

	db, err := NewDatabase(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	rdb, err := NewRedis(cfg)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

		if err := db.AutoMigrate(&Conversion{}); err != nil {
		log.Fatalf("migrasi tabel: %v", err)
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		pgOK := db.WithContext(ctx).Exec("SELECT 1").Error == nil
		redisOK := rdb.Ping(ctx).Err() == nil

		code := http.StatusOK
		status := "UP"
		if !pgOK || !redisOK {
			code = http.StatusServiceUnavailable
			status = "DOWN"
		}

		jsonOK(c, code, gin.H{
			"status":   status,
			"postgres": pgOK,
			"redis":    redisOK,
		})
	})

	log.Printf("API jalan di :%s (mode=%s)", cfg.AppPort, cfg.AppEnv)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}

// Helper response dipakai semua handler nanti.
type envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func jsonOK(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Success: true, Data: data})
}

func jsonErr(c *gin.Context, status int, message string) {
	c.JSON(status, envelope{Success: false, Error: message})
}