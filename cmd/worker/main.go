package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/doguhan/phone-app/internal/analytics"
	"github.com/doguhan/phone-app/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := connectPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	store := analytics.NewPostgresOutboxStore(pool)
	worker := analytics.NewOutboxWorker(store, 5*time.Second, 100, logger)
	worker.RegisterHandler("review.completed", func(_ context.Context, ev analytics.OutboxEvent) error {
		logger.Info("processed review.completed event",
			"event_id", ev.ID,
			"created_at", ev.CreatedAt,
			"payload", string(ev.Payload),
		)
		return nil
	})

	logger.Info("starting outbox worker")
	if err := worker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("outbox worker stopped with error", "error", err)
		os.Exit(1)
	}
	logger.Info("outbox worker stopped")
}

func connectPostgres(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(pingCtx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}
