package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/whoAngeel/archive-repository/internal/service"
)

type Handler struct {
	service       *service.Service
	maxUploadSize int
}

func NewHandler(service *service.Service, maxUploadSize int) *Handler {
	return &Handler{service: service, maxUploadSize: maxUploadSize}
}

func (h *Handler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, int64(h.maxUploadSize))

	mr, err := c.Request.MultipartReader()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if part.FormName() != "file" {
			continue
		}

		fileId, err := h.service.Upload(part, part.FileName())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": fileId})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "no file field in request"})
}
