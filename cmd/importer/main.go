package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/doguhan/phone-app/internal/config"
	"github.com/doguhan/phone-app/internal/content"
	"github.com/doguhan/phone-app/internal/search"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	source := flag.String("source", "", "dictionary source: jmdict, kanjidic, or meilisearch")
	filePath := flag.String("file", "", "path to XML source file (required for jmdict and kanjidic)")
	flag.Parse()

	if *source == "" {
		slog.Error("--source flag is required")
		os.Exit(1)
	}
	if (*source == "jmdict" || *source == "kanjidic") && *filePath == "" {
		slog.Error("--file flag is required for XML sources")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	var count int
	switch *source {
	case "jmdict":
		f, openErr := os.Open(*filePath)
		if openErr != nil {
			slog.Error("failed to open input file", "path", *filePath, "error", openErr)
			os.Exit(1)
		}
		defer func() { _ = f.Close() }()
		count, err = content.ParseAndImportJMdict(ctx, f, pool)
	case "kanjidic":
		f, openErr := os.Open(*filePath)
		if openErr != nil {
			slog.Error("failed to open input file", "path", *filePath, "error", openErr)
			os.Exit(1)
		}
		defer func() { _ = f.Close() }()
		count, err = content.ParseAndImportKanjidic(ctx, f, pool)
	case "meilisearch":
		meili := search.NewClient(cfg.MeilisearchURL, cfg.MeilisearchKey)
		defer meili.Close()
		indexer := search.NewIndexer(meili)
		count, err = indexer.SyncFromPostgres(ctx, pool)
	default:
		slog.Error("unsupported source", "source", *source)
		os.Exit(1)
	}

	if err != nil {
		slog.Error("import failed", "source", *source, "imported", count, "error", err)
		os.Exit(1)
	}

	slog.Info("import completed successfully", "source", *source, "imported", count)
}
