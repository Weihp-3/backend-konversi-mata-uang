package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type rateClient struct {
	baseURL string
	http    *http.Client
}

func newRateClient(baseURL string) *rateClient {
	return &rateClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 8 * time.Second},
	}
}

func (c *rateClient) getRates(ctx context.Context, base string) (*RateResponse, error) {
	url := fmt.Sprintf("%s/latest?base=%s", c.baseURL, base)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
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
