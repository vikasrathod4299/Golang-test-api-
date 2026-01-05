// Package auth contains handlers for application
package auth

import (
	"encoding/json"
	"errors"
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

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req SignUpRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		h.respondError(w, "Invlid JSON body", http.StatusBadRequest, nil)
		return
	}

	if decoder.More() {
		h.respondError(w, "Multiple JSON objects not allowed", http.StatusBadRequest, nil)
		return
	}

	if validationErrors := req.Validate(); len(validationErrors) > 0 {
		h.respondError(w, "Validation failed", http.StatusBadRequest, validationErrors)
		return
	}

	user, err := h.service.SignUp(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrUserExists) {
			h.respondError(w, "User already exists", http.StatusConflict, nil)
		}
		h.logger.Error("SignUp failed", slog.String("error", err.Error()))
		h.respondError(w, "Internal server error", http.StatusInternalServerError, nil)
		return
	}

	h.respondJSON(w, http.StatusCreated, SignUpResponse{
		Message: "User created successfully",
		UserId:  user.ID,
	})
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) respondError(w http.ResponseWriter, message string, status int, details map[string]string) {
	h.respondJSON(w, status, ErrorResponse{
		Error:   message,
		Details: details,
	})
}
