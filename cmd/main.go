// Package main is entry point for our application
package main

import (
	"log/slog"
	"os"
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

	if err := api.run(api.mount()); err != nil {
		logger.Error("Error starting server", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
