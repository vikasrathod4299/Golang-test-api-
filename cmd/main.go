// Package main is entry point for our application
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5"
	"github.com/vikasrathod4299/test-web-server/internals/env"
)

func main() {
	cfg := &config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString(
				"GOOSE_DBSTRING",
				"postgresql://postgres:rathod1234vikas@localhost:5432/testdb",
			),
		},
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// Database connection
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		logger.Error("Unable to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer conn.Close(ctx)

	logger.Info("Connected to database", slog.String("dsn", cfg.db.dsn))

	api := application{
		config: cfg,
		logger: logger,
		db:     conn,
	}

	if err := api.run(ctx); err != nil {
		logger.Error("Error starting server", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
