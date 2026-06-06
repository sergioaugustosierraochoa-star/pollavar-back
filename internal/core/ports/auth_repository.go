package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User, credentials domain.UserCredentials) (domain.User, error)
	FindByIdentifier(ctx context.Context, identifier string) (domain.User, domain.UserCredentials, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
	UpdateProfile(ctx context.Context, user domain.User) (domain.User, error)
	UpdateCredentials(ctx context.Context, credentials domain.UserCredentials) error
}

type SessionRepository interface {
	Create(ctx context.Context, userID string, expiresAt time.Time) (domain.Session, error)
	Get(ctx context.Context, token string) (domain.Session, error)
	DeleteByUserID(ctx context.Context, userID string) error
}

type PasswordResetRepository interface {
	Create(ctx context.Context, reset domain.PasswordReset) (domain.PasswordReset, error)
	GetValidByTokenHash(ctx context.Context, tokenHash string, now time.Time) (domain.PasswordReset, error)
	CompletePasswordReset(ctx context.Context, resetID string, credentials domain.UserCredentials, usedAt time.Time) error
	DeletePendingByUserID(ctx context.Context, userID string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(password string, encodedHash string) bool
}

type EmailSender interface {
	SendPasswordReset(ctx context.Context, message PasswordResetEmail) error
}
