// Package auth contains handlers for application
package auth

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
)

type handler struct {
	service Service
	logger  *slog.Logger
}

func NewHandler(service Service, logger *slog.Logger) *handler {
	return &handler{
		service: service,
		logger:  logger,
	}
}

type SignUPRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User struct {
	Email    string
	Password string
}

var (
	users = make(map[string]User)
	mu    sync.Mutex
)

func (h *handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req SignUPRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invliad json body", http.StatusBadRequest)
		return
	}

	if decoder.More() {
		http.Error(w, "Multiple josn objects not allowed", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := users[req.Email]; exists {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}
	users[req.Email] = User{
		Email:    req.Email,
		Password: req.Password,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "User created successfully",
	})
}
