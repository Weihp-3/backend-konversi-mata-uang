package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/response"
	"github.com/gin-gonic/gin"
)

var allowedUploadTypes = map[string]string{
	".csv":  "text/csv",
	".json": "application/json",
	".txt":  "text/plain",
}

// Upload godoc
// @Summary Upload file ke S3/MinIO
// @Description Mengunggah file CSV, JSON, atau TXT (maksimal sesuai MAX_UPLOAD_MB).
// @Tags upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File yang akan diunggah"
// @Success 201 {object} response.Envelope{data=model.UploadResponse}
// @Failure 400 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Router /api/v1/upload [post]
func (h *Handler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "file wajib diisi")
		return
	}
	defer file.Close()

	if header.Size > h.maxUploadBytes {
		response.Fail(c, http.StatusRequestEntityTooLarge, fmt.Sprintf("ukuran file melebihi %d MB", h.maxUploadBytes/(1024*1024)))
		return
	}

	contentType, ok := allowedUploadTypes[strings.ToLower(path.Ext(header.Filename))]
	if !ok {
		response.Fail(c, http.StatusBadRequest, "jenis file harus csv, json, atau txt")
		return
	}
	if h.storage == nil {
		response.Fail(c, http.StatusServiceUnavailable, "penyimpanan S3 belum dikonfigurasi")
		return
	}

	now := time.Now().UTC()
	key := fmt.Sprintf("exports/%s/%s-%s", now.Format("20060102"), randomToken(), sanitizeFileName(header.Filename))

	objectURL, err := h.storage.Put(c.Request.Context(), key, file, header.Size, contentType)
	if err != nil {
		response.Fail(c, http.StatusBadGateway, err.Error())
		return
	}

	response.OK(c, http.StatusCreated, model.UploadResponse{
		Key:         key,
		URL:         objectURL,
		Size:        header.Size,
		ContentType: contentType,
	})
}

func randomToken() string {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func sanitizeFileName(name string) string {
	name = path.Base(strings.TrimSpace(name))
	var builder strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			builder.WriteRune(r)
		default:
			builder.WriteRune('_')
		}
	}
	if builder.Len() == 0 {
		return "file"
	}
	return builder.String()
}
