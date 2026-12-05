// Package cache membungkus Redis untuk cache-aside kurs.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/config"
	"github.com/redis/go-redis/v9"
)

// Cache menyimpan koneksi Redis dan TTL default untuk entri kurs.
type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

// New membuat koneksi Redis dan memverifikasinya.
func New(cfg *config.Config) (*Cache, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL tidak valid: %w", err)
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	ttl := time.Duration(cfg.CacheTTLMin) * time.Minute
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}

	return &Cache{client: client, ttl: ttl}, nil
}

// Ping mengecek koneksi Redis dengan context dari request.
func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// GetJSON mengambil entri cache dan meng-unmarshal ke dst.
// Mengembalikan false untuk cache miss atau data rusak.
func (c *Cache) GetJSON(ctx context.Context, key string, dst any) bool {
	raw, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return false
	}
	return true
}

// SetJSON menyimpan entri cache dengan TTL yang dikonfigurasi.
func (c *Cache) SetJSON(ctx context.Context, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal cache: %w", err)
	}
	if err := c.client.Set(ctx, key, raw, c.ttl).Err(); err != nil {
		return fmt.Errorf("set cache: %w", err)
	}
	return nil
}

// Close menutup koneksi Redis.
func (c *Cache) Close() error {
	return c.client.Close()
}
