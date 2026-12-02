package handler

import (
	"errors"
	"net/http"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/response"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/service"
	"github.com/gin-gonic/gin"
)

// Convert godoc
// @Summary Konversi mata uang
// @Description Mengubah sejumlah uang dari satu mata uang ke mata uang lain, lalu menyimpan riwayatnya.
// @Tags conversion
// @Accept json
// @Produce json
// @Param request body model.ConvertRequest true "Body konversi"
// @Success 200 {object} response.Envelope{data=model.ConvertResponse}
// @Failure 400 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Router /api/v1/convert [post]
func (h *Handler) Convert(c *gin.Context) {
	var req model.ConvertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "body tidak valid: "+err.Error())
		return
	}

	result, err := h.service.Convert(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCurrency), errors.Is(err, service.ErrUnsupportedCurrency):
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
