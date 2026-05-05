package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/service"
)

type Cache interface {
	Get(ctx context.Context, code string) (string, error)
	Set(ctx context.Context, code, originalURL string) error
}

type RedirectSvc interface {
	GetByCode(ctx context.Context, code string) (*model.URL, error)
}

type AnalyticsRecorder interface {
	RecordClick(ctx context.Context, shortCode, userAgent, ip string) error
}

type RedirectHandler struct {
	svc       RedirectSvc
	cache     Cache
	analytics AnalyticsRecorder
}

func NewRedirectHandler(svc RedirectSvc, cache Cache, analytics AnalyticsRecorder) *RedirectHandler {
	return &RedirectHandler{svc: svc, cache: cache, analytics: analytics}
}

func (h *RedirectHandler) Handle(c *ginext.Context) {
	code := c.Param("code")
	ctx := c.Request.Context()

	if originalURL, err := h.cache.Get(ctx, code); err == nil && originalURL != "" {
		if err := h.analytics.RecordClick(ctx, code, c.Request.UserAgent(), realIP(c.Request)); err != nil {
			zlog.Logger.Warn().Err(err).Str("code", code).Msg("failed to record click")
		}
		c.Redirect(http.StatusFound, originalURL)
		return
	} else if err != nil {
		zlog.Logger.Warn().Err(err).Str("code", code).Msg("failed to read redirect cache")
	}

	u, err := h.svc.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, ginext.H{"error": "short URL not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		return
	}

	if err := h.cache.Set(ctx, code, u.Original); err != nil {
		zlog.Logger.Warn().Err(err).Str("code", code).Msg("failed to warm redirect cache")
	}

	if err := h.analytics.RecordClick(ctx, code, c.Request.UserAgent(), realIP(c.Request)); err != nil {
		zlog.Logger.Warn().Err(err).Str("code", code).Msg("failed to record click")
	}

	c.Redirect(http.StatusFound, u.Original)
}
