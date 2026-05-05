package postgres

import (
	"context"
	"fmt"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/Falcon50012/url-shortener/internal/model"
)

type AnalyticsRepository struct {
	pg *pgxdriver.Postgres
}

func NewAnalyticsRepository(pg *pgxdriver.Postgres) *AnalyticsRepository {
	return &AnalyticsRepository{pg: pg}
}

func (r *AnalyticsRepository) RecordClick(ctx context.Context, shortCode, userAgent, ip string) error {
	const query = `
		INSERT INTO clicks (short_code, user_agent, ip)
		VALUES ($1, $2, $3)
	`
	_, err := r.pg.Pool.Exec(ctx, query, shortCode, userAgent, ip)
	return err
}

func (r *AnalyticsRepository) GetTotalClicks(ctx context.Context, shortCode string) (int64, error) {
	const query = `
		SELECT COUNT(*)
		FROM clicks
		WHERE short_code = $1
	`
	var count int64
	err := r.pg.Pool.QueryRow(ctx, query, shortCode).Scan(&count)
	return count, err
}

func (r *AnalyticsRepository) GetUniqueUserAgentsCount(ctx context.Context, shortCode string) (int64, error) {
	rawSQL := `
		SELECT COUNT(DISTINCT COALESCE(user_agent, 'unknown'))
		FROM clicks
		WHERE short_code = $1
	`
	var count int64
	err := r.pg.Pool.QueryRow(ctx, rawSQL, shortCode).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("AnalyticsRepository.GetUniqueUserAgentsCount: %w", err)
	}
	return count, nil
}

func (r *AnalyticsRepository) GetClicksByDay(ctx context.Context, shortCode string) ([]model.DayStat, error) {
	rawSQL := `
		SELECT TO_CHAR(clicked_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS day, COUNT(*) AS cnt
		FROM clicks
		WHERE short_code = $1
		GROUP BY day
		ORDER BY day DESC
		LIMIT 30
	`
	rows, err := r.pg.Pool.Query(ctx, rawSQL, shortCode)
	if err != nil {
		return nil, fmt.Errorf("AnalyticsRepository.GetClicksByDay: %w", err)
	}
	defer rows.Close()

	var stats []model.DayStat
	for rows.Next() {
		var s model.DayStat
		if err := rows.Scan(&s.Date, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

func (r *AnalyticsRepository) GetClicksByMonth(ctx context.Context, shortCode string) ([]model.MonthStat, error) {
	rawSQL := `
		SELECT TO_CHAR(clicked_at AT TIME ZONE 'UTC', 'YYYY-MM') AS month, COUNT(*) AS cnt
		FROM clicks
		WHERE short_code = $1
		GROUP BY month
		ORDER BY month DESC
		LIMIT 12
	`
	rows, err := r.pg.Pool.Query(ctx, rawSQL, shortCode)
	if err != nil {
		return nil, fmt.Errorf("AnalyticsRepository.GetClicksByMonth: %w", err)
	}
	defer rows.Close()

	var stats []model.MonthStat
	for rows.Next() {
		var s model.MonthStat
		if err := rows.Scan(&s.Month, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

func (r *AnalyticsRepository) GetTopUserAgents(ctx context.Context, shortCode string) ([]model.UserAgentStat, error) {
	rawSQL := `
		SELECT COALESCE(user_agent, 'unknown') AS ua, COUNT(*) AS cnt
		FROM clicks
		WHERE short_code = $1
		GROUP BY ua
		ORDER BY cnt DESC
		LIMIT 10
	`
	rows, err := r.pg.Pool.Query(ctx, rawSQL, shortCode)
	if err != nil {
		return nil, fmt.Errorf("AnalyticsRepository.GetTopUserAgents: %w", err)
	}
	defer rows.Close()

	var stats []model.UserAgentStat
	for rows.Next() {
		var s model.UserAgentStat
		if err := rows.Scan(&s.UserAgent, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}
