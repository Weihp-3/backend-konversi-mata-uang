// Package provider mengambil kurs dari penyedia eksternal (Frankfurter).
package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// RateResponse adalah bentuk response /latest?base=USD dari Frankfurter.
type RateResponse struct {
	Amount float64            `json:"amount"`
	Base   string             `json:"base"`
	Date   string             `json:"date"`
	Rates  map[string]float64 `json:"rates"`
}

// Client adalah klien HTTP untuk penyedia kurs.
type Client struct {
	baseURL string
	http    *http.Client
}

// New membuat klien kurs dengan timeout 8 detik.
func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 8 * time.Second},
	}
}

// GetRates mengambil kurs terbaru untuk mata uang basis tertentu.
func (c *Client) GetRates(ctx context.Context, base string) (*RateResponse, error) {
	url := fmt.Sprintf("%s/latest?base=%s", c.baseURL, base)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("buat request kurs: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request kurs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status kurs: %d", resp.StatusCode)
	}

	var out RateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode kurs: %w", err)
	}
	if out.Rates == nil {
		return nil, fmt.Errorf("response kurs kosong")
	}
	return &out, nil
}
