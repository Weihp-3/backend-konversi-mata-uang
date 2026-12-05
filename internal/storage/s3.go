// Package storage menyediakan upload objek ke S3 atau MinIO yang kompatibel.
package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage membungkus klien S3/MinIO dan bucket tujuan.
type Storage struct {
	client    *minio.Client
	bucket    string
	region    string
	publicURL string
	useSSL    bool
}

// New membuat klien S3 tanpa kredensial, storage dinonaktifkan dan
// mengembalikan nil. S3Endpoint kosong berarti AWS S3, sedangkan
// http://host:9000 berarti S3 lokal tanpa TLS.
func New(cfg *config.Config) (*Storage, error) {
	if cfg.S3AccessKey == "" || cfg.S3SecretKey == "" {
		return nil, nil
	}

	endpoint := cfg.S3Endpoint
	useSSL := true

	if endpoint != "" {
		parsed, err := url.Parse(endpoint)
		if err != nil {
			return nil, fmt.Errorf("S3_ENDPOINT tidak valid: %w", err)
		}
		if parsed.Host != "" {
			endpoint = parsed.Host
		} else {
			endpoint = parsed.Path
		}
		switch parsed.Scheme {
		case "http":
			useSSL = false
		case "https", "":
			useSSL = true
		default:
			return nil, fmt.Errorf("skema S3_ENDPOINT tidak didukung: %s", parsed.Scheme)
		}
	} else {
		endpoint = "s3.amazonaws.com"
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: useSSL,
		Region: cfg.S3Region,
	})
	if err != nil {
		return nil, fmt.Errorf("buat klien S3: %w", err)
	}

	return &Storage{
		client:    client,
		bucket:    cfg.S3Bucket,
		region:    cfg.S3Region,
		publicURL: strings.TrimRight(cfg.S3PublicURL, "/"),
		useSSL:    useSSL,
	}, nil
}

// EnsureBucket membuat bucket jika belum ada (dipakai untuk MinIO lokal).
func (s *Storage) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("cek bucket: %w", err)
	}
	if exists {
		return nil
	}
	if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{Region: s.region}); err != nil {
		return fmt.Errorf("buat bucket: %w", err)
	}
	return nil
}

// Put mengunggah objek dan mengembalikan URL publik bila dikonfigurasi,
// jika tidak maka key objek yang dikembalikan.
func (s *Storage) Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, s.bucket, key, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("upload objek: %w", err)
	}
	if s.publicURL != "" {
		return s.publicURL + "/" + key, nil
	}
	return key, nil
}

// PresignedURL membuat URL unduh sementara untuk objek tertentu.
func (s *Storage) PresignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	signedURL, err := s.client.PresignedGetObject(ctx, s.bucket, key, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("presigned url: %w", err)
	}
	return signedURL.String(), nil
}
