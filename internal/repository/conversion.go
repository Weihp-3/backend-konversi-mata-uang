// Package repository berisi akses data PostgreSQL untuk riwayat konversi.
package repository

import (
	"context"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"gorm.io/gorm"
)

// Repository menyimpan koneksi GORM.
type Repository struct {
	db *gorm.DB
}

// New membuat repository baru.
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan satu riwayat konversi.
func (r *Repository) Create(ctx context.Context, conversion *model.Conversion) error {
	return r.db.WithContext(ctx).Create(conversion).Error
}

// List mengambil riwayat terbaru dengan pagination.
func (r *Repository) List(ctx context.Context, limit, offset int) ([]model.Conversion, error) {
	var items []model.Conversion
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error
	return items, err
}

// Count menghitung total seluruh riwayat konversi.
func (r *Repository) Count(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&model.Conversion{}).Count(&total).Error
	return total, err
}
