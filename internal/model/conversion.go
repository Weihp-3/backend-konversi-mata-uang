// Package model mendefinisikan entity database dan DTO API.
package model

import "time"

// Conversion adalah baris riwayat konversi di PostgreSQL.
type Conversion struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	From      string    `gorm:"size:3;not null;index" json:"from"`
	To        string    `gorm:"size:3;not null;index" json:"to"`
	Amount    float64   `gorm:"not null" json:"amount"`
	Rate      float64   `gorm:"not null" json:"rate"`
	Result    float64   `gorm:"not null" json:"result"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// ConvertRequest adalah body POST /api/v1/convert.
type ConvertRequest struct {
	From   string  `json:"from" binding:"required,len=3" example:"USD"`
	To     string  `json:"to" binding:"required,len=3" example:"IDR"`
	Amount float64 `json:"amount" binding:"required,gt=0" example:"100"`
}

// ConvertResponse adalah hasil konversi.
type ConvertResponse struct {
	ID     uint    `json:"id" example:"1"`
	From   string  `json:"from" example:"USD"`
	To     string  `json:"to" example:"IDR"`
	Amount float64 `json:"amount" example:"100"`
	Rate   float64 `json:"rate" example:"16250.5"`
	Result float64 `json:"result" example:"1625050"`
	Date   string  `json:"date" example:"2026-12-02"`
	Cached bool    `json:"cached" example:"false"`
}

// RatesResponse adalah daftar kurs untuk satu mata uang basis.
type RatesResponse struct {
	Base   string             `json:"base" example:"USD"`
	Date   string             `json:"date" example:"2026-12-02"`
	Rates  map[string]float64 `json:"rates"`
	Cached bool               `json:"cached" example:"false"`
}

// HistoryItem adalah satu baris riwayat konversi.
type HistoryItem struct {
	ID        uint      `json:"id" example:"1"`
	From      string    `json:"from" example:"USD"`
	To        string    `json:"to" example:"IDR"`
	Amount    float64   `json:"amount" example:"100"`
	Rate      float64   `json:"rate" example:"16250.5"`
	Result    float64   `json:"result" example:"1625050"`
	CreatedAt time.Time `json:"created_at"`
}

// HistoryResponse membawa daftar riwayat beserta informasi pagination.
type HistoryResponse struct {
	Items  []HistoryItem `json:"items"`
	Limit  int           `json:"limit" example:"20"`
	Offset int           `json:"offset" example:"0"`
	Total  int64         `json:"total" example:"1"`
}

// UploadResponse adalah hasil upload file ke S3/MinIO.
type UploadResponse struct {
	Key         string `json:"key" example:"exports/20261202/123-export.csv"`
	URL         string `json:"url" example:"https://bucket.s3.amazonaws.com/exports/20261202/123-export.csv"`
	Size        int64  `json:"size" example:"128"`
	ContentType string `json:"content_type" example:"text/csv"`
}

// HealthResponse adalah status koneksi dependency aplikasi.
type HealthResponse struct {
	Status   string `json:"status" example:"UP"`
	Postgres bool   `json:"postgres" example:"true"`
	Redis    bool   `json:"redis" example:"true"`
}
