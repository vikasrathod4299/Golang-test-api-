package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	repo "github.com/vikasrathod4299/test-web-server/internals/adapters/sqlc"
	"github.com/vikasrathod4299/test-web-server/internals/auth"
	"github.com/vikasrathod4299/test-web-server/internals/products"
)

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("All is well!"))
	})

	authService := auth.NewService(repo.New(app.db))
	authHandler := auth.NewHandler(authService, app.logger)

	productsService := products.NewService()
	productsHandler := products.NewHandler(productsService, app.logger)

	// Auth routes
	r.Post("/sign-up", authHandler.SignUp)
	r.Post("/sign-in", authHandler.SignIn)

	// Products routes
	r.Get("/products", productsHandler.ListProducts)

	return r
}

func (app *application) run(ctx context.Context) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      app.mount(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	errChan := make(chan error, 1)

	go func() {
		app.logger.Info("Server starting on port", slog.String("addr", app.config.addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		app.logger.Info("Server shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		app.logger.Error("Gracefull shutdown failed", slog.String("error", err.Error()))
	} else {
		app.logger.Info("Server shutdown gracefully")
	}

	return nil
}

type application struct {
	config *config
	logger *slog.Logger
	db     *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
