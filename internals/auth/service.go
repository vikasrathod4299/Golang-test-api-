// Package auth will handler authentcation
package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	repo "github.com/vikasrathod4299/test-web-server/internals/adapters/sqlc"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists         = errors.New("User already exists")
	ErrInValidCredentials = errors.New("Invalid email or password")
	ErrUserNotExist       = errors.New("User does not exist")
)

type Service interface {
	SignUp(ctx context.Context, req *SignUpRequest) (*User, error)
	SignIn(ctx context.Context, req *SignInRequest) (*User, error)
}

type service struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &service{
		repo: repo,
	}
}

func (service *service) SignUp(ctx context.Context, req *SignUpRequest) (*User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := service.repo.Signup(ctx, repo.SignupParams{
		Email:    req.Email,
		Password: string(hashedPassword),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserExists
		}
		return nil, err
	}

	return &User{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}

func (service *service) SignIn(ctx context.Context, req *SignInRequest) (*User, error) {
	user, err := service.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotExist
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("Invalid email or password")
	}

	return &User{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}
