// Package service berisi logika bisnis konversi mata uang.
package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/provider"
)

// Error-domain yang dipetakan handler ke HTTP status.
var (
	ErrInvalidCurrency     = errors.New("kode mata uang tidak valid")
	ErrUnsupportedCurrency = errors.New("mata uang tidak didukung")
	ErrRateProvider        = errors.New("gagal mengambil kurs dari penyedia")
)

// RateProvider kontrak pengambil kurs, bisa diganti di test.
type RateProvider interface {
	GetRates(ctx context.Context, base string) (*provider.RateResponse, error)
}

// RateCache kontrak cache kurs, bisa diganti di test.
type RateCache interface {
	GetJSON(ctx context.Context, key string, dst any) bool
	SetJSON(ctx context.Context, key string, value any) error
}

// ConversionRepository kontrak penyimpanan riwayat konversi.
type ConversionRepository interface {
	Create(ctx context.Context, conversion *model.Conversion) error
	List(ctx context.Context, limit, offset int) ([]model.Conversion, error)
	Count(ctx context.Context) (int64, error)
}

// Service mengorkestrasi provider, cache, dan repository.
type Service struct {
	provider RateProvider
	cache    RateCache
	repo     ConversionRepository
}

// New membuat service dengan dependency yang diberikan.
func New(p RateProvider, c RateCache, r ConversionRepository) *Service {
	return &Service{provider: p, cache: c, repo: r}
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// Convert melakukan konversi amount dari From ke To lalu menyimpan riwayatnya.
func (s *Service) Convert(ctx context.Context, req model.ConvertRequest) (*model.ConvertResponse, error) {
	from := normalize(req.From)
	to := normalize(req.To)

	if !currencyCode.MatchString(from) || !currencyCode.MatchString(to) {
		return nil, fmt.Errorf("%w: gunakan kode ISO 4217 tiga huruf", ErrInvalidCurrency)
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("%w: amount harus lebih dari 0", ErrInvalidCurrency)
	}

	rate := 1.0
	date := time.Now().UTC().Format("2006-01-02")
	cached := false

	if from != to {
		rates, hit, err := s.getRates(ctx, from)
		if err != nil {
			return nil, err
		}
		value, ok := rates.Rates[to]
		if !ok {
			return nil, fmt.Errorf("%w: %s -> %s", ErrUnsupportedCurrency, from, to)
		}
		rate = value
		date = rates.Date
		cached = hit
	}

	result := math.Round(req.Amount*rate*1e6) / 1e6
	record := &model.Conversion{
		From:   from,
		To:     to,
		Amount: req.Amount,
		Rate:   rate,
		Result: result,
	}
	if err := s.repo.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("simpan riwayat konversi: %w", err)
	}

	return &model.ConvertResponse{
		ID:     record.ID,
		From:   from,
		To:     to,
		Amount: req.Amount,
		Rate:   rate,
		Result: result,
		Date:   date,
		Cached: cached,
	}, nil
}

// Rates mengambil seluruh kurs terbaru untuk satu mata uang basis.
func (s *Service) Rates(ctx context.Context, base string) (*model.RatesResponse, error) {
	base = normalize(base)
	if !currencyCode.MatchString(base) {
		return nil, fmt.Errorf("%w: gunakan kode ISO 4217 tiga huruf", ErrInvalidCurrency)
	}

	rates, cached, err := s.getRates(ctx, base)
	if err != nil {
		return nil, err
	}
	return &model.RatesResponse{
		Base:   base,
		Date:   rates.Date,
		Rates:  rates.Rates,
		Cached: cached,
	}, nil
}

// History mengambil riwayat konversi dengan pagination.
func (s *Service) History(ctx context.Context, limit, offset int) (*model.HistoryResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ambil riwayat: %w", err)
	}
	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("hitung riwayat: %w", err)
	}

	items := make([]model.HistoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.HistoryItem{
			ID:        row.ID,
			From:      row.From,
			To:        row.To,
			Amount:    row.Amount,
			Rate:      row.Rate,
			Result:    row.Result,
			CreatedAt: row.CreatedAt,
		})
	}
	return &model.HistoryResponse{Items: items, Limit: limit, Offset: offset, Total: total}, nil
}

func (s *Service) getRates(ctx context.Context, base string) (*provider.RateResponse, bool, error) {
	key := "rates:latest:" + base

	if s.cache != nil {
		var cached provider.RateResponse
		if s.cache.GetJSON(ctx, key, &cached) && cached.Rates != nil {
			return &cached, true, nil
		}
	}

	fresh, err := s.provider.GetRates(ctx, base)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %v", ErrRateProvider, err)
	}

	if s.cache != nil {
		if err := s.cache.SetJSON(ctx, key, fresh); err != nil {
			log.Printf("peringatan: gagal menulis cache %s: %v", key, err)
		}
	}
	return fresh, false, nil
}

func normalize(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}
