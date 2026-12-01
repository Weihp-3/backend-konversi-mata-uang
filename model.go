package main

import "time"

// Conversion = tabel riwayat konversi di PostgreSQL.
type Conversion struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	From      string    `gorm:"size:3;not null;index" json:"from"`
	To        string    `gorm:"size:3;not null;index" json:"to"`
	Amount    float64   `gorm:"not null" json:"amount"`
	Rate      float64   `gorm:"not null" json:"rate"`
	Result    float64   `gorm:"not null" json:"result"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// ConvertRequest = body POST /api/v1/convert.
type ConvertRequest struct {
	From   string  `json:"from" binding:"required,len=3"`
	To     string  `json:"to" binding:"required,len=3"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// RateResponse = bentuk response Frankfurter /latest?base=USD.
type RateResponse struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}