package api

import (
	"net/http"

	"github.com/ericsson/s3-proxy/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func NewRouter(s3Svc service.S3Service, logger *zap.SugaredLogger) *gin.Engine {
	r := gin.Default()

	h := &handler{
		s3Svc:  s3Svc,
		logger: logger,
	}

	api := r.Group("/api/v1")
	{
		api.GET("/objects", h.listObjects)
		api.GET("/objects/:key", h.getObject)
		api.POST("/objects/:key", h.uploadObject)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

type handler struct {
	s3Svc  service.S3Service
	logger *zap.SugaredLogger
}

func (h *handler) listObjects(c *gin.Context) {
	keys, err := h.s3Svc.ListObjects(c.Request.Context())
	if err != nil {
		h.logger.Errorw("failed to list objects", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list objects"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"objects": keys})
}

func (h *handler) getObject(c *gin.Context) {
	key := c.Param("key")
	body, err := h.s3Svc.GetObject(c.Request.Context(), key)
	if err != nil {
		h.logger.Errorw("failed to get object", "key", key, "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "object not found"})
		return
	}
	defer body.Close()

	c.DataFromReader(http.StatusOK, -1, "application/octet-stream", body, nil)
}

func (h *handler) uploadObject(c *gin.Context) {
	key := c.Param("key")
	err := h.s3Svc.PutObject(c.Request.Context(), key, c.Request.Body)
	if err != nil {
		h.logger.Errorw("failed to upload object", "key", key, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload object"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "object uploaded successfully"})
}
