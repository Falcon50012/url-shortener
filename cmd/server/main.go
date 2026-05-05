package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	"github.com/wb-go/wbf/zlog"

	"github.com/Falcon50012/url-shortener/internal/config"
	"github.com/Falcon50012/url-shortener/internal/handler"
	"github.com/Falcon50012/url-shortener/internal/repository/cache"
	pgRepo "github.com/Falcon50012/url-shortener/internal/repository/postgres"
	"github.com/Falcon50012/url-shortener/internal/service"
)

func main() {
	zlog.Init()
	log, err := logger.InitLogger(
		logger.ZapEngine,
		"shortener",
		"dev",
		logger.WithLevel(logger.InfoLevel),
	)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to init logger")
	}

	cfg, err := config.Load()
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to load config")
	}

	pg, err := pgxdriver.New(
		cfg.DB.DSN,
		log,
		pgxdriver.MaxPoolSize(50),
		pgxdriver.MaxConnAttempts(10),
		pgxdriver.BaseRetryDelay(500*time.Millisecond),
	)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer pg.Close()

	redisCache, err := cache.New(cfg.Redis.Address, cfg.Redis.Password)
	if err != nil {
		zlog.Logger.Warn().Err(err).Msg("redis unavailable — caching disabled")
		redisCache = nil
	}

	urlRepo := pgRepo.NewURLRepository(pg)
	analyticsRepo := pgRepo.NewAnalyticsRepository(pg)

	shortenerSvc := service.NewShortenerService(urlRepo, cfg.App.BaseURL)
	analyticsSvc := service.NewAnalyticsService(analyticsRepo, urlRepo)

	var cacheLayer handler.Cache
	if redisCache != nil {
		cacheLayer = redisCache
	} else {
		cacheLayer = &noopCache{}
	}

	shortenH := handler.NewShortenHandler(shortenerSvc)
	redirectH := handler.NewRedirectHandler(shortenerSvc, cacheLayer, analyticsSvc)
	analyticsH := handler.NewAnalyticsHandler(analyticsSvc)

	engine := ginext.New(cfg.App.GinMode)
	engine.Use(ginext.Recovery())
	engine.Use(handler.RequestLogger())

	engine.GET("/", func(c *ginext.Context) {
		c.File("./static/index.html")
	})

	engine.POST("/shorten", shortenH.Handle)
	engine.GET("/s/:code", redirectH.Handle)
	engine.GET("/analytics/:code", analyticsH.Handle)

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      engine,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		zlog.Logger.Info().Str("port", cfg.App.Port).Msg("server starting")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zlog.Logger.Fatal().Err(err).Msg("server error")
		}
	}()

	<-quit
	zlog.Logger.Info().Msg("shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		zlog.Logger.Error().Err(err).Msg("server forced to shutdown")
	}
	zlog.Logger.Info().Msg("server stopped")
}

type noopCache struct{}

func (n *noopCache) Get(_ context.Context, _ string) (string, error) { return "", nil }
func (n *noopCache) Set(_ context.Context, _, _ string) error        { return nil }
