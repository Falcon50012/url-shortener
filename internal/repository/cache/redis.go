package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	wbredis "github.com/wb-go/wbf/redis"
	"github.com/wb-go/wbf/retry"
)

const (
	cacheTTL      = time.Hour
	retryAttempts = 3
	retryDelay    = 200 * time.Millisecond
	retryBackoff  = 2
)

type RedisCache struct {
	client   *wbredis.Client
	strategy retry.Strategy
}

func New(address, password string) (*RedisCache, error) {
	opts := wbredis.Options{
		Address:   address,
		Password:  password,
		MaxMemory: "256mb",
		Policy:    "allkeys-lru",
	}
	client, err := wbredis.Connect(opts)
	if err != nil {
		return nil, err
	}
	return &RedisCache{
		client: client,
		strategy: retry.Strategy{
			Attempts: retryAttempts,
			Delay:    retryDelay,
			Backoff:  retryBackoff,
		},
	}, nil
}

func (r *RedisCache) Get(ctx context.Context, code string) (string, error) {
	val, err := r.client.GetWithRetry(ctx, r.strategy, code)
	if err != nil {
		if errors.Is(err, wbredis.NoMatches) {
			return "", nil
		}
		return "", fmt.Errorf("RedisCache.Get: %w", err)
	}
	return val, nil
}

func (r *RedisCache) Set(ctx context.Context, code, originalURL string) error {
	return r.client.SetWithExpirationAndRetry(ctx, r.strategy, code, originalURL, cacheTTL)
}
