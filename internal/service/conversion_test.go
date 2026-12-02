package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/provider"
)

type fakeProvider struct {
	rates map[string]float64
	date  string
	err   error
	calls int
}

func (f *fakeProvider) GetRates(_ context.Context, base string) (*provider.RateResponse, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &provider.RateResponse{Base: base, Date: f.date, Rates: f.rates}, nil
}

type fakeCache struct {
	store map[string]string
}

func newFakeCache() *fakeCache {
	return &fakeCache{store: make(map[string]string)}
}

func (f *fakeCache) GetJSON(_ context.Context, key string, dst any) bool {
	raw, ok := f.store[key]
	if !ok {
		return false
	}
	return json.Unmarshal([]byte(raw), dst) == nil
}

func (f *fakeCache) SetJSON(_ context.Context, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.store[key] = string(raw)
	return nil
}

type fakeRepo struct {
	records []model.Conversion
}

func (f *fakeRepo) Create(_ context.Context, record *model.Conversion) error {
	record.ID = uint(len(f.records) + 1)
	record.CreatedAt = time.Now().UTC()
	f.records = append(f.records, *record)
	return nil
}

func (f *fakeRepo) List(_ context.Context, limit, offset int) ([]model.Conversion, error) {
	if offset >= len(f.records) {
		return []model.Conversion{}, nil
	}
	end := offset + limit
	if end > len(f.records) {
		end = len(f.records)
	}
	return f.records[offset:end], nil
}

func (f *fakeRepo) Count(_ context.Context) (int64, error) {
	return int64(len(f.records)), nil
}

func TestConvert(t *testing.T) {
	tests := []struct {
		name       string
		req        model.ConvertRequest
		provider   *fakeProvider
		wantErr    error
		wantResult float64
		wantCached bool
	}{
		{
			name: "konversi USD ke IDR",
			req:  model.ConvertRequest{From: "USD", To: "IDR", Amount: 100},
			provider: &fakeProvider{
				date:  "2026-12-02",
				rates: map[string]float64{"IDR": 16250.5, "EUR": 0.9},
			},
			wantResult: 1625050,
		},
		{
			name: "kode huruf kecil dinormalisasi",
			req:  model.ConvertRequest{From: " usd ", To: "idr", Amount: 2},
			provider: &fakeProvider{
				date:  "2026-12-02",
				rates: map[string]float64{"IDR": 16000},
			},
			wantResult: 32000,
		},
		{
			name: "mata uang sama memakai rate 1",
			req:  model.ConvertRequest{From: "IDR", To: "IDR", Amount: 50000},
			provider: &fakeProvider{
				date:  "2026-12-02",
				rates: map[string]float64{},
			},
			wantResult: 50000,
		},
		{
			name:     "mata uang tujuan tidak didukung",
			req:      model.ConvertRequest{From: "USD", To: "XXX", Amount: 100},
			provider: &fakeProvider{date: "2026-12-02", rates: map[string]float64{"IDR": 16000}},
			wantErr:  ErrUnsupportedCurrency,
		},
		{
			name:     "kode mata uang tidak valid",
			req:      model.ConvertRequest{From: "US", To: "IDR", Amount: 100},
			provider: &fakeProvider{date: "2026-12-02", rates: map[string]float64{"IDR": 16000}},
			wantErr:  ErrInvalidCurrency,
		},
		{
			name:     "amount harus positif",
			req:      model.ConvertRequest{From: "USD", To: "IDR", Amount: 0},
			provider: &fakeProvider{date: "2026-12-02", rates: map[string]float64{"IDR": 16000}},
			wantErr:  ErrInvalidCurrency,
		},
		{
			name:     "penyedia kurs gagal",
			req:      model.ConvertRequest{From: "USD", To: "IDR", Amount: 100},
			provider: &fakeProvider{err: errors.New("network down")},
			wantErr:  ErrRateProvider,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := New(tt.provider, newFakeCache(), repo)

			got, err := svc.Convert(context.Background(), tt.req)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, ingin %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if got.Result != tt.wantResult {
				t.Errorf("Result = %v, ingin %v", got.Result, tt.wantResult)
			}
			if got.Cached != tt.wantCached {
				t.Errorf("Cached = %v, ingin %v", got.Cached, tt.wantCached)
			}
			if len(repo.records) != 1 {
				t.Errorf("riwayat tersimpan = %d, ingin 1", len(repo.records))
			}
		})
	}
}

func TestRatesCacheAside(t *testing.T) {
	providerStub := &fakeProvider{date: "2026-12-02", rates: map[string]float64{"IDR": 16000}}
	cacheStub := newFakeCache()
	svc := New(providerStub, cacheStub, &fakeRepo{})

	first, err := svc.Rates(context.Background(), "USD")
	if err != nil {
		t.Fatalf("panggilan pertama: %v", err)
	}
	if first.Cached {
		t.Error("panggilan pertama seharusnya cache miss")
	}

	second, err := svc.Rates(context.Background(), "USD")
	if err != nil {
		t.Fatalf("panggilan kedua: %v", err)
	}
	if !second.Cached {
		t.Error("panggilan kedua seharusnya cache hit")
	}
	if providerStub.calls != 1 {
		t.Errorf("provider dipanggil %d kali, ingin 1", providerStub.calls)
	}
	if !strings.HasPrefix(second.Base, "USD") {
		t.Errorf("Base = %q", second.Base)
	}
}

func TestHistoryPagination(t *testing.T) {
	repo := &fakeRepo{}
	for i := 0; i < 3; i++ {
		if err := repo.Create(context.Background(), &model.Conversion{From: "USD", To: "IDR", Amount: 1}); err != nil {
			t.Fatal(err)
		}
	}
	svc := New(&fakeProvider{}, newFakeCache(), repo)

	result, err := svc.History(context.Background(), 2, 1)
	if err != nil {
		t.Fatalf("History(): %v", err)
	}
	if result.Total != 3 {
		t.Errorf("Total = %d, ingin 3", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("Items = %d, ingin 2", len(result.Items))
	}
	if result.Limit != 2 || result.Offset != 1 {
		t.Errorf("pagination = %d/%d", result.Limit, result.Offset)
	}
}
