package products

import (
	"log/slog"
	"net/http"
)

type Handler struct {
	service Service
	logger  *slog.Logger
}

func NewHandler(service Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
}
