package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"subscriptions/internal/config"
	"subscriptions/internal/httpapi"
	"subscriptions/internal/repository/postgres"
	"subscriptions/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Server *http.Server
	pool   *pgxpool.Pool
}

func New(cfg config.Config, logger *slog.Logger) (*App, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	repository := postgres.NewSubscriptionRepository(pool)
	subscriptionService := service.NewSubscriptionService(repository)

	handler := httpapi.NewRouter(logger, subscriptionService)

	server := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return &App{
		Server: server,
		pool:   pool,
	}, nil
}

func (a *App) Close(ctx context.Context) error {
	if err := a.Server.Shutdown(ctx); err != nil {
		return err
	}

	a.pool.Close()

	return nil
}
