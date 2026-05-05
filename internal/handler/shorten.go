package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/wb-go/wbf/ginext"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/service"
)

type ShortenRequest struct {
	URL   string `json:"url"   binding:"required"`
	Alias string `json:"alias"`
}

type ShortenResponse struct {
	ShortURL  string `json:"short_url"`
	ShortCode string `json:"short_code"`
	Original  string `json:"original_url"`
}

type ShortenerSvc interface {
	Shorten(ctx context.Context, originalURL, alias string) (*model.URL, error)
	ShortURL(code string) string
}

type ShortenHandler struct {
	svc ShortenerSvc
}

func NewShortenHandler(svc ShortenerSvc) *ShortenHandler {
	return &ShortenHandler{svc: svc}
}

func (h *ShortenHandler) Handle(c *ginext.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "request body must contain a valid JSON with 'url' field"})
		return
	}

	u, err := h.svc.Shorten(c.Request.Context(), req.URL, req.Alias)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		case errors.Is(err, service.ErrAliasTaken):
			c.JSON(http.StatusConflict, ginext.H{"error": err.Error()})
		case errors.Is(err, service.ErrAliasInvalid):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		case errors.Is(err, service.ErrAliasTooLong):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, ShortenResponse{
		ShortURL:  h.svc.ShortURL(u.ShortCode),
		ShortCode: u.ShortCode,
		Original:  u.Original,
	})
}
