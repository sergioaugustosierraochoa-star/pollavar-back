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

type ChangePasswordInput struct {
	Token           string
	CurrentPassword string
	NewPassword     string
}

type RequestPasswordResetInput struct {
	Identifier string
}

type ResetPasswordInput struct {
	Token       string
	NewPassword string
}

type UpdateProfileInput struct {
	Token    string
	Name     string
	Username string
	Email    string
}

type AuthResult struct {
	User      domain.User
	Token     string
	ExpiresAt time.Time
}

type PasswordResetEmail struct {
	ToName    string
	ToEmail   string
	ResetURL  string
	ExpiresAt time.Time
}

type AuthUseCase interface {
	Register(ctx context.Context, input RegisterUserInput) (AuthResult, error)
	Login(ctx context.Context, input LoginInput) (AuthResult, error)
	Profile(ctx context.Context, token string) (domain.User, error)
	UpdateProfile(ctx context.Context, input UpdateProfileInput) (domain.User, error)
	ChangePassword(ctx context.Context, input ChangePasswordInput) error
	RequestPasswordReset(ctx context.Context, input RequestPasswordResetInput) error
	ResetPassword(ctx context.Context, input ResetPasswordInput) error
}
