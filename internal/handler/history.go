package handler

import (
	"net/http"
	"strconv"

	"github.com/Weihp-3/backend-konversi-mata-uang/internal/model"
	"github.com/Weihp-3/backend-konversi-mata-uang/internal/response"
	"github.com/gin-gonic/gin"
)

// History godoc
// @Summary Riwayat konversi
// @Description Mengambil riwayat konversi dari PostgreSQL dengan pagination.
// @Tags history
// @Produce json
// @Param limit query int false "Jumlah data per halaman" default(20)
// @Param offset query int false "Offset awal data" default(0)
// @Success 200 {object} response.Envelope{data=model.HistoryResponse}
// @Failure 500 {object} response.Envelope
// @Router /api/v1/history [get]
func (h *Handler) History(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		limit = 20
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil {
		offset = 0
	}

	var result *model.HistoryResponse
	result, err = h.service.History(c.Request.Context(), limit, offset)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(c, http.StatusOK, result)
}
