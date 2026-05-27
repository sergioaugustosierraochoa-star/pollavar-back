package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type RegisterUserInput struct {
	Name     string
	Username string
	Email    string
	Password string
}

type LoginInput struct {
	Identifier string
	Password   string
}

type AuthResult struct {
	User      domain.User
	Token     string
	ExpiresAt time.Time
}

type AuthUseCase interface {
	Register(ctx context.Context, input RegisterUserInput) (AuthResult, error)
	Login(ctx context.Context, input LoginInput) (AuthResult, error)
	Profile(ctx context.Context, token string) (domain.User, error)
}
