package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/Falcon50012/url-shortener/internal/model"
	"github.com/Falcon50012/url-shortener/internal/repository"
)

type URLRepository struct {
	pg *pgxdriver.Postgres
}

func NewURLRepository(pg *pgxdriver.Postgres) *URLRepository {
	return &URLRepository{pg: pg}
}

func (r *URLRepository) Create(ctx context.Context, shortCode, original string) (*model.URL, error) {
	const query = `
		INSERT INTO urls (short_code, original)
		VALUES ($1, $2)
		RETURNING id, short_code, original, created_at
	`

	var u model.URL
	err := r.pg.Pool.QueryRow(ctx, query, shortCode, original).Scan(&u.ID, &u.ShortCode, &u.Original, &u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, repository.ErrAlreadyExists
		}
		return nil, fmt.Errorf("URLRepository.Create exec: %w", err)
	}
	return &u, nil
}

func (r *URLRepository) GetByShortCode(ctx context.Context, code string) (*model.URL, error) {
	const query = `
		SELECT id, short_code, original, created_at
		FROM urls
		WHERE short_code = $1
	`

	var u model.URL
	err := r.pg.Pool.QueryRow(ctx, query, code).Scan(&u.ID, &u.ShortCode, &u.Original, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("URLRepository.GetByShortCode exec: %w", err)
	}
	return &u, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return strings.Contains(err.Error(), "23505")
}
