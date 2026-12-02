// Package response berisi format envelope JSON yang dipakai semua handler.
package response

import "github.com/gin-gonic/gin"

// Envelope membungkus seluruh response API.
type Envelope struct {
	Success bool   `json:"success" example:"true"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// OK mengirim response sukses.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Success: true, Data: data})
}

// Fail mengirim response gagal.
func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, Envelope{Success: false, Error: message})
}
