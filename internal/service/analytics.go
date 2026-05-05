package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/repository"
)

type AnalyticsRepository interface {
	RecordClick(ctx context.Context, shortCode, userAgent, ip string) error
	GetTotalClicks(ctx context.Context, shortCode string) (int64, error)
	GetUniqueUserAgentsCount(ctx context.Context, shortCode string) (int64, error)
	GetClicksByDay(ctx context.Context, shortCode string) ([]model.DayStat, error)
	GetClicksByMonth(ctx context.Context, shortCode string) ([]model.MonthStat, error)
	GetTopUserAgents(ctx context.Context, shortCode string) ([]model.UserAgentStat, error)
}

type URLLookupRepository interface {
	GetByShortCode(ctx context.Context, code string) (*model.URL, error)
}

type AnalyticsService struct {
	analyticsRepo AnalyticsRepository
	urlRepo       URLLookupRepository
}

func NewAnalyticsService(analyticsRepo AnalyticsRepository, urlRepo URLLookupRepository) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
		urlRepo:       urlRepo,
	}
}

func (s *AnalyticsService) RecordClick(ctx context.Context, shortCode, userAgent, ip string) error {
	return s.analyticsRepo.RecordClick(ctx, shortCode, userAgent, ip)
}

func (s *AnalyticsService) GetAnalytics(ctx context.Context, shortCode string) (*model.Analytics, error) {
	urlRecord, err := s.urlRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics url: %w", err)
	}

	type result[T any] struct {
		val T
		err error
	}

	totalCh := make(chan result[int64], 1)
	uniqueUACh := make(chan result[int64], 1)
	dayCh := make(chan result[[]model.DayStat], 1)
	monthCh := make(chan result[[]model.MonthStat], 1)
	uaCh := make(chan result[[]model.UserAgentStat], 1)

	go func() {
		v, e := s.analyticsRepo.GetTotalClicks(ctx, shortCode)
		totalCh <- result[int64]{v, e}
	}()
	go func() {
		v, e := s.analyticsRepo.GetUniqueUserAgentsCount(ctx, shortCode)
		uniqueUACh <- result[int64]{v, e}
	}()
	go func() {
		v, e := s.analyticsRepo.GetClicksByDay(ctx, shortCode)
		dayCh <- result[[]model.DayStat]{v, e}
	}()
	go func() {
		v, e := s.analyticsRepo.GetClicksByMonth(ctx, shortCode)
		monthCh <- result[[]model.MonthStat]{v, e}
	}()
	go func() {
		v, e := s.analyticsRepo.GetTopUserAgents(ctx, shortCode)
		uaCh <- result[[]model.UserAgentStat]{v, e}
	}()

	totalRes := <-totalCh
	uniqueUARes := <-uniqueUACh
	dayRes := <-dayCh
	monthRes := <-monthCh
	uaRes := <-uaCh

	if totalRes.err != nil {
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics total: %w", totalRes.err)
	}
	if uniqueUARes.err != nil {
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics unique user agents: %w", uniqueUARes.err)
	}
	if dayRes.err != nil {
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics by day: %w", dayRes.err)
	}
	if monthRes.err != nil {
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics by month: %w", monthRes.err)
	}
	if uaRes.err != nil {
		return nil, fmt.Errorf("AnalyticsService.GetAnalytics user agents: %w", uaRes.err)
	}

	return &model.Analytics{
		ShortCode:        shortCode,
		OriginalURL:      urlRecord.Original,
		TotalClicks:      totalRes.val,
		UniqueUserAgents: uniqueUARes.val,
		ClicksByDay:      dayRes.val,
		ClicksByMonth:    monthRes.val,
		TopUserAgents:    uaRes.val,
	}, nil
}
