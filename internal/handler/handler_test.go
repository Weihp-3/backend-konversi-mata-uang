package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/provider"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/service"
	"github.com/gin-gonic/gin"
)

type stubProvider struct{}

func (stubProvider) GetRates(_ context.Context, base string) (*provider.RateResponse, error) {
	return &provider.RateResponse{
		Base:  base,
		Date:  "2026-12-02",
		Rates: map[string]float64{"IDR": 16000, "EUR": 0.9},
	}, nil
}

type stubCache struct{}

func (stubCache) GetJSON(context.Context, string, any) bool  { return false }
func (stubCache) SetJSON(context.Context, string, any) error { return nil }

type stubRepo struct {
	records []model.Conversion
}

func (r *stubRepo) Create(_ context.Context, record *model.Conversion) error {
	record.ID = uint(len(r.records) + 1)
	r.records = append(r.records, *record)
	return nil
}

func (r *stubRepo) List(_ context.Context, limit, offset int) ([]model.Conversion, error) {
	if offset >= len(r.records) {
		return []model.Conversion{}, nil
	}
	end := offset + limit
	if end > len(r.records) {
		end = len(r.records)
	}
	return r.records[offset:end], nil
}

func (r *stubRepo) Count(context.Context) (int64, error) {
	return int64(len(r.records)), nil
}

func testRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	svc := service.New(stubProvider{}, stubCache{}, &stubRepo{})
	h := New(svc, nil, nil, nil, 1024)
	router := gin.New()
	h.Register(router)
	return router
}

func decodeEnvelope(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("response bukan JSON: %v (%s)", err, body)
	}
	return payload
}

func TestConvertEndpoint(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{
			name: "valid",
			body: `{"from":"USD","to":"IDR","amount":100}`,
			want: http.StatusOK,
		},
		{
			name: "amount kosong",
			body: `{"from":"USD","to":"IDR"}`,
			want: http.StatusBadRequest,
		},
		{
			name: "mata uang tidak valid",
			body: `{"from":"US","to":"IDR","amount":100}`,
			want: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/convert", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			testRouter().ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, ingin %d (body: %s)", rec.Code, tt.want, rec.Body.String())
			}
			payload := decodeEnvelope(t, rec.Body.Bytes())
			if success, ok := payload["success"].(bool); !ok || success != (tt.want == http.StatusOK) {
				t.Errorf("success = %v", payload["success"])
			}
		})
	}
}

func TestRatesAndHistoryEndpoints(t *testing.T) {
	router := testRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rates?base=USD", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rates status = %d (body: %s)", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/history?limit=10", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("history status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	payload := decodeEnvelope(t, rec.Body.Bytes())
	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("data tidak berbentuk objek: %v", payload["data"])
	}
	if data["total"] != float64(0) {
		t.Errorf("total = %v, ingin 0", data["total"])
	}
}

func TestUploadTanpaFile(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload", nil)
	rec := httptest.NewRecorder()
	testRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400 (body: %s)", rec.Code, rec.Body.String())
	}
}
