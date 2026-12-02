// Package handler berisi HTTP handler dan pendaftaran rute Gin.
package handler

import (
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/cache"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/service"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/storage"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// Handler menyimpan seluruh dependency yang dipakai HTTP handler.
type Handler struct {
	service        *service.Service
	storage        *storage.Storage
	cache          *cache.Cache
	db             *gorm.DB
	maxUploadBytes int64
}

// New membuat Handler baru.
func New(svc *service.Service, store *storage.Storage, c *cache.Cache, db *gorm.DB, maxUploadBytes int64) *Handler {
	return &Handler{
		service:        svc,
		storage:        store,
		cache:          c,
		db:             db,
		maxUploadBytes: maxUploadBytes,
	}
}

// Register mendaftarkan health check, Swagger UI, dan rute API v1.
func (h *Handler) Register(r *gin.Engine) {
	r.GET("/health", h.Health)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		v1.POST("/convert", h.Convert)
		v1.GET("/rates", h.Rates)
		v1.GET("/history", h.History)
		v1.POST("/upload", h.Upload)
	}
}
