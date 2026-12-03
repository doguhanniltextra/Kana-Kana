package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"

	"github.com/doguhan/phone-app/internal/config"
	"github.com/doguhan/phone-app/internal/search"
	"github.com/doguhan/phone-app/internal/srs"
	"github.com/doguhan/phone-app/internal/user"
	"github.com/doguhan/phone-app/migrations"
	"github.com/doguhan/phone-app/pkg/fsrs"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "run database migrations and exit")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := connectPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if *migrateOnly {
		if err := runMigrations(pool); err != nil {
			slog.Error("failed to run migrations", "error", err)
			os.Exit(1)
		}
		slog.Info("migrations completed successfully")
		return
	}

	rdb, err := connectRedis(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			slog.Error("failed to close redis", "error", err)
		}
	}()

	tokenManager, err := user.NewTokenManager(cfg.PasetoSecretKey)
	if err != nil {
		slog.Error("failed to init token manager", "error", err)
		os.Exit(1)
	}

	var googleVerifier user.GoogleVerifier
	if cfg.GoogleClientID != "" {
		gv, err := user.NewOIDCGoogleVerifier(ctx, cfg.GoogleClientID)
		if err != nil {
			slog.Error("failed to init google oidc verifier", "error", err)
			os.Exit(1)
		}
		googleVerifier = gv
	} else {
		slog.Warn("GOOGLE_CLIENT_ID is not set; /v1/auth/google will reject tokens")
	}

	userRepo := user.NewPostgresRepository(pool)
	userSvc := user.NewService(userRepo, tokenManager, googleVerifier)
	userHandler := user.NewHandler(userSvc, tokenManager)
	leaderboardSvc := user.NewLeaderboardService(rdb)
	streakSvc := user.NewStreakService(pool, rdb)
	progressSvc := user.NewProgressService(pool, leaderboardSvc, streakSvc)
	leaderboardHandler := user.NewLeaderboardHandler(pool, leaderboardSvc, tokenManager)

	fsrsScheduler := fsrs.NewScheduler(0.9)
	dueQueue := srs.NewRedisDueQueue(rdb)
	srsRepo := srs.NewPostgresRepository(pool)
	srsSvc := srs.NewService(srsRepo, dueQueue, fsrsScheduler)
	srsSvc.SetReviewProgress(progressSvc)
	srsHandler := srs.NewHandler(srsSvc, tokenManager)

	meiliClient := search.NewClient(cfg.MeilisearchURL, cfg.MeilisearchKey)
	defer meiliClient.Close()
	searcher := search.NewMeiliSearcher(meiliClient, pool)
	lookupRepo := search.NewPostgresLookupRepository(pool)
	analyzer := search.NewTextAnalyzer(lookupRepo)
	searchHandler := search.NewHandler(searcher, analyzer, tokenManager)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Use(corsMiddleware)

	router.Get("/health", healthHandler(pool, rdb))
	router.Route("/v1", func(r chi.Router) {
		userHandler.RegisterRoutes(r)
		leaderboardHandler.RegisterRoutes(r)
		srsHandler.RegisterRoutes(r)
		searchHandler.RegisterRoutes(r)
	})

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("starting HTTP server", "port", cfg.AppPort, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("shutting down gracefully...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	slog.Info("server stopped")
}

func connectPostgres(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(pingCtx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}

func connectRedis(ctx context.Context, redisURL string) (*redis.Client, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	rdb := redis.NewClient(opt)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return rdb, nil
}

func runMigrations(pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func() {
		_ = db.Close()
	}()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}
	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

func healthHandler(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "ok"
		redisStatus := "ok"
		overallStatus := "ok"
		httpCode := http.StatusOK

		if err := pool.Ping(pingCtx); err != nil {
			dbStatus = "error"
			overallStatus = "degraded"
			httpCode = http.StatusServiceUnavailable
		}
		if err := rdb.Ping(pingCtx).Err(); err != nil {
			redisStatus = "error"
			overallStatus = "degraded"
			httpCode = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpCode)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": overallStatus,
			"db":     dbStatus,
			"redis":  redisStatus,
		})
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
