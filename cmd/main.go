// Package main is entry point for our application
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := &config{
		addr: ":8080",
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	api := application{
		config: cfg,
		logger: logger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := api.run(ctx); err != nil {
		logger.Error("Error starting server", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
