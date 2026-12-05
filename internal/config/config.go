// Package config memuat konfigurasi aplikasi dari environment variable.
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi runtime aplikasi.
type Config struct {
	AppEnv      string
	AppPort     string
	SwaggerHost string

	DatabaseURL string
	RedisURL    string
	CacheTTLMin int

	// S3Endpoint kosong berarti AWS S3. Diisi http://host:9000 untuk S3 lokal.
	S3Endpoint  string
	S3Region    string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3PathStyle bool
	S3PublicURL string
	MaxUploadMB int64

	RateAPIURL string
}

// Load membaca file .env (hanya dipakai saat lokal) lalu menggabungkannya
// dengan environment variable yang sudah ada.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppEnv:      getEnv("APP_ENV", "local"),
		AppPort:     getEnv("APP_PORT", "8080"),
		SwaggerHost: getEnv("SWAGGER_HOST", "localhost:8080"),

		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/konversi_uang?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),
		CacheTTLMin: getInt("CACHE_TTL_MINUTES", 30),

		S3Endpoint:  getEnv("S3_ENDPOINT", ""),
		S3Region:    getEnv("S3_REGION", "us-east-1"),
		S3Bucket:    getEnv("S3_BUCKET", "konversi-exports"),
		S3AccessKey: getEnv("S3_ACCESS_KEY", ""),
		S3SecretKey: getEnv("S3_SECRET_KEY", ""),
		S3PathStyle: getBool("S3_PATH_STYLE", true),
		S3PublicURL: getEnv("S3_PUBLIC_URL", ""),
		MaxUploadMB: getInt64("MAX_UPLOAD_MB", 5),

		RateAPIURL: getEnv("RATE_API_URL", "https://api.frankfurter.app"),
	}
}

// IsProduction menandakan aplikasi berjalan di environment produksi.
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func getBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
