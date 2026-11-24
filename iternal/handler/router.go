package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"url.sortener/iternal/service"
)

type Handler struct {
	shortenService *service.ShortenService
}

func NewHandler(shortenService *service.ShortenService) *gin.Engine {
	h := &Handler{
		shortenService: shortenService,
	}

	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.GET("/health", healthHandler)
		api.POST("/shorten", h.shortenHandler)
	}

	router.GET("/:code", h.codeHandler)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

type ShortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *Handler) shortenHandler(c *gin.Context) {
	var req ShortenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.shortenService.Shorten(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"short_url": result})
}

func (h *Handler) codeHandler(c *gin.Context) {
	code := c.Param("code")

	originalURL, err := h.shortenService.GetOriginalURL(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}
