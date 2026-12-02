package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/response"
	"github.com/gin-gonic/gin"
)

// Health godoc
// @Summary Health check
// @Description Memeriksa koneksi PostgreSQL dan Redis.
// @Tags health
// @Produce json
// @Success 200 {object} response.Envelope{data=model.HealthResponse}
// @Failure 503 {object} response.Envelope
// @Router /health [get]
func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	pgOK := h.db.WithContext(ctx).Exec("SELECT 1").Error == nil
	redisOK := h.cache.Ping(ctx) == nil

	status := "UP"
	code := http.StatusOK
	if !pgOK || !redisOK {
		status = "DOWN"
		code = http.StatusServiceUnavailable
	}

	response.OK(c, code, model.HealthResponse{
		Status:   status,
		Postgres: pgOK,
		Redis:    redisOK,
	})
}
