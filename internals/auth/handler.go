// Package auth contains handlers for application
package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/vikasrathod4299/test-web-server/internals/httpx"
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

	if httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	user, err := h.service.SignUp(r.Context(), &req)
	if err != nil {
		h.logger.Error("SignUp failed", slog.String("error", err.Error()))
		if errors.Is(err, ErrUserExists) {
			httpx.RespondError(w, "User already exists", http.StatusConflict, nil)
			return
		}
		httpx.RespondError(w, "Internal server error", http.StatusInternalServerError, nil)
		return
	}

	httpx.RespondJSON(w, http.StatusCreated, SignUpResponse{
		Message: "User created successfully",
		UserId:  user.ID,
	})
}

func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	var req SignInRequest
	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	user, err := h.service.SignIn(r.Context(), &req)
	if err != nil {
		h.logger.Error("SignIn failed", slog.String("error", err.Error()))
		if errors.Is(err, ErrUserNotExist) {
			httpx.RespondError(w, "User not found!", http.StatusBadRequest, nil)
			return
		}
		if errors.Is(err, ErrInValidCredentials) {
			httpx.RespondError(w, "Invalid email or password", http.StatusUnauthorized, nil)
			return
		}
		httpx.RespondError(w, "Internal server error", http.StatusInternalServerError, nil)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, SignInResponse{
		Message: "Sign in successful",
		UserId:  string(user.ID),
	})
	return
}
