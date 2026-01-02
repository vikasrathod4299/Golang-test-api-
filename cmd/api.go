package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vikasrathod4299/test-web-server/internals/auth"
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

	authHandler := auth.NewHandler(nil, app.logger)

	r.Post("/sign-up", authHandler.SignUp)

	return r
}

func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:    app.config.addr,
		Handler: h,
	}

	log.Printf("Server is running on port: %s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config *config
	logger *slog.Logger
}

type config struct {
	addr  string
	dbURL string
}
