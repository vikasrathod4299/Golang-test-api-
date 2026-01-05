// Package auth will handler authentcation
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
)

var ErrUserExists = errors.New("User already exists")

var (
	users = make(map[string]*User)
	mu    sync.RWMutex
)

type Service interface {
	SignUp(ctx context.Context, req *SignUpRequest) (*User, error)
}

type service struct {
	// repo
}

func NewService() Service {
	return &service{}
}

func (service *service) SignUp(ctx context.Context, req *SignUpRequest) (*User, error) {
	mu.Lock()
	_, exists := users[req.Email]
	defer mu.Unlock()

	if exists {
		return nil, ErrUserExists
	}

	user := &User{
		ID:       generageID(),
		Email:    req.Email,
		Password: req.Password,
	}

	users[req.Email] = user

	return user, nil
}

func generageID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
