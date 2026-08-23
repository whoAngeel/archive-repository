package handler

import (
	"io"
	"net/http"

	"charm.land/log/v2"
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
		log.Error("failed to read multipart", "err", err, "remote", c.ClientIP())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Error("failed to read part", "err", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if part.FormName() != "file" {
			continue
		}

		filename := part.FileName()
		log.Info("upload started", "filename", filename, "remote", c.ClientIP())

		fileId, err := h.service.Upload(part, filename)
		if err != nil {
			log.Error("upload failed", "filename", filename, "err", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		log.Info("upload complete", "filename", filename, "id", fileId)
		c.JSON(http.StatusCreated, gin.H{"id": fileId})
		return
	}

	log.Warn("upload request without file field", "remote", c.ClientIP())
	c.JSON(http.StatusBadRequest, gin.H{"error": "no file field in request"})
}
