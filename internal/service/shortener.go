package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"regexp"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/repository"
)

const (
	base62Chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength  = 7
	maxRetries  = 5
	aliasMaxLen = 50
)

var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var ErrInvalidURL = errors.New("invalid URL: must start with http:// or https://")

var ErrAliasTaken = errors.New("alias already taken")

var ErrAliasInvalid = errors.New("alias may only contain letters, digits, hyphens and underscores")

var ErrAliasTooLong = errors.New("alias is too long")

type URLRepository interface {
	Create(ctx context.Context, shortCode, original string) (*model.URL, error)
	GetByShortCode(ctx context.Context, code string) (*model.URL, error)
}

type ShortenerService struct {
	repo    URLRepository
	baseURL string
}

func NewShortenerService(repo URLRepository, baseURL string) *ShortenerService {
	return &ShortenerService{
		repo:    repo,
		baseURL: baseURL,
	}
}

func (s *ShortenerService) Shorten(ctx context.Context, originalURL, alias string) (*model.URL, error) {
	if err := validateURL(originalURL); err != nil {
		return nil, err
	}

	if alias != "" {
		return s.createWithAlias(ctx, originalURL, alias)
	}
	return s.createGenerated(ctx, originalURL)
}

func (s *ShortenerService) GetByCode(ctx context.Context, code string) (*model.URL, error) {
	u, err := s.repo.GetByShortCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("ShortenerService.GetByCode: %w", err)
	}
	return u, nil
}

func (s *ShortenerService) ShortURL(code string) string {
	return s.baseURL + "/s/" + code
}

func (s *ShortenerService) createWithAlias(ctx context.Context, original, alias string) (*model.URL, error) {
	if !aliasPattern.MatchString(alias) {
		return nil, ErrAliasInvalid
	}
	if len(alias) > aliasMaxLen {
		return nil, fmt.Errorf("%w (max %d chars)", ErrAliasTooLong, aliasMaxLen)
	}

	u, err := s.repo.Create(ctx, alias, original)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, ErrAliasTaken
		}
		return nil, fmt.Errorf("ShortenerService.createWithAlias: %w", err)
	}
	return u, nil
}

func (s *ShortenerService) createGenerated(ctx context.Context, original string) (*model.URL, error) {
	for range maxRetries {
		code := s.generateCode()
		u, err := s.repo.Create(ctx, code, original)
		if err == nil {
			return u, nil
		}
		if !errors.Is(err, repository.ErrAlreadyExists) {
			return nil, fmt.Errorf("ShortenerService.createGenerated: %w", err)
		}
	}
	return nil, fmt.Errorf("failed to generate unique code after %d attempts", maxRetries)
}

func (s *ShortenerService) generateCode() string {
	b := make([]byte, codeLength)
	for i := range b {
		b[i] = base62Chars[rand.Intn(len(base62Chars))]
	}
	return string(b)
}

func validateURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ErrInvalidURL
	}
	return nil
}
