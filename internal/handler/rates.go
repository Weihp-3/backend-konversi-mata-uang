package handler

import (
	"errors"
	"net/http"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/response"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/service"
	"github.com/gin-gonic/gin"
)

// Rates godoc
// @Summary Daftar kurs terbaru
// @Description Mengambil semua kurs terbaru untuk satu mata uang basis (default USD).
// @Tags rates
// @Produce json
// @Param base query string false "Kode mata uang basis" default(USD)
// @Success 200 {object} response.Envelope{data=model.RatesResponse}
// @Failure 400 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Router /api/v1/rates [get]
func (h *Handler) Rates(c *gin.Context) {
	base := c.Query("base")
	if base == "" {
		base = "USD"
	}

	var result *model.RatesResponse
	result, err := h.service.Rates(c.Request.Context(), base)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCurrency):
			response.Fail(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrRateProvider):
			response.Fail(c, http.StatusBadGateway, err.Error())
		default:
			response.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(c, http.StatusOK, result)
}
