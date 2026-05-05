package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/wb-go/wbf/ginext"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/service"
)

type FullAnalyticsSvc interface {
	GetAnalytics(ctx context.Context, shortCode string) (*model.Analytics, error)
}

type AnalyticsHandler struct {
	svc FullAnalyticsSvc
}

func NewAnalyticsHandler(svc FullAnalyticsSvc) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) Handle(c *ginext.Context) {
	code := c.Param("code")
	analytics, err := h.svc.GetAnalytics(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, ginext.H{"error": "short URL not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, analytics)
}
