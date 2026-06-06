package usecases

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

const sessionTTL = 24 * time.Hour

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

type AuthService struct {
	users    ports.UserRepository
	sessions ports.SessionRepository
	hasher   ports.PasswordHasher
	now      func() time.Time
}

func NewAuthService(users ports.UserRepository, sessions ports.SessionRepository, hasher ports.PasswordHasher) AuthService {
	return AuthService{
		users:    users,
		sessions: sessions,
		hasher:   hasher,
		now:      time.Now,
	}
}

func (s AuthService) Register(ctx context.Context, input ports.RegisterUserInput) (ports.AuthResult, error) {
	name := strings.TrimSpace(input.Name)
	username := normalizeUsername(input.Username)
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return ports.AuthResult{}, domain.ErrInvalidInput
	}

	if name == "" || !usernamePattern.MatchString(username) || !isValidPassword(input.Password) {
		return ports.AuthResult{}, domain.ErrInvalidInput
	}

	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return ports.AuthResult{}, err
	}

	now := s.now().UTC()
	user := domain.User{
		Name:      name,
		Username:  username,
		Email:     email,
		Role:      domain.UserRoleParticipant,
		CreatedAt: now,
		UpdatedAt: now,
	}

	createdUser, err := s.users.Create(ctx, user, domain.UserCredentials{
		PasswordHash: passwordHash,
		UpdatedAt:    now,
	})
	if err != nil {
		return ports.AuthResult{}, err
	}

	return s.createAuthResult(ctx, createdUser)
}

func (s AuthService) Login(ctx context.Context, input ports.LoginInput) (ports.AuthResult, error) {
	identifier := normalizeIdentifier(input.Identifier)
	if identifier == "" || input.Password == "" {
		return ports.AuthResult{}, domain.ErrInvalidCredentials
	}

	user, credentials, err := s.users.FindByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return ports.AuthResult{}, domain.ErrInvalidCredentials
		}

		return ports.AuthResult{}, err
	}

	if !s.hasher.Compare(input.Password, credentials.PasswordHash) {
		return ports.AuthResult{}, domain.ErrInvalidCredentials
	}

	return s.createAuthResult(ctx, user)
}

func (s AuthService) Profile(ctx context.Context, token string) (domain.User, error) {
	session, err := s.validSession(ctx, token)
	if err != nil {
		return domain.User{}, err
	}

	return s.users.GetByID(ctx, session.UserID)
}

func (s AuthService) UpdateProfile(ctx context.Context, input ports.UpdateProfileInput) (domain.User, error) {
	name := strings.TrimSpace(input.Name)
	username := normalizeUsername(input.Username)
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return domain.User{}, domain.ErrInvalidInput
	}
	if name == "" || !usernamePattern.MatchString(username) {
		return domain.User{}, domain.ErrInvalidInput
	}

	session, err := s.validSession(ctx, input.Token)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.users.GetByID(ctx, session.UserID)
	if err != nil {
		return domain.User{}, err
	}
	user.Name = name
	user.Username = username
	user.Email = email
	user.UpdatedAt = s.now().UTC()

	return s.users.UpdateProfile(ctx, user)
}

func (s AuthService) ChangePassword(ctx context.Context, input ports.ChangePasswordInput) error {
	if input.CurrentPassword == "" || !isValidPassword(input.NewPassword) {
		return domain.ErrInvalidInput
	}

	session, err := s.validSession(ctx, input.Token)
	if err != nil {
		return err
	}
	user, err := s.users.GetByID(ctx, session.UserID)
	if err != nil {
		return err
	}
	_, credentials, err := s.users.FindByIdentifier(ctx, user.Email)
	if err != nil {
		return err
	}
	if !s.hasher.Compare(input.CurrentPassword, credentials.PasswordHash) {
		return domain.ErrInvalidCredentials
	}
	if s.hasher.Compare(input.NewPassword, credentials.PasswordHash) {
		return domain.ErrInvalidInput
	}

	passwordHash, err := s.hasher.Hash(input.NewPassword)
	if err != nil {
		return err
	}

	err = s.users.UpdateCredentials(ctx, domain.UserCredentials{
		UserID:       session.UserID,
		PasswordHash: passwordHash,
		UpdatedAt:    s.now().UTC(),
	})
	if err != nil {
		return err
	}

	return s.sessions.DeleteByUserID(ctx, session.UserID)
}

func (s AuthService) validSession(ctx context.Context, token string) (domain.Session, error) {
	session, err := s.sessions.Get(ctx, strings.TrimSpace(token))
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			return domain.Session{}, domain.ErrUnauthorized
		}

		return domain.Session{}, err
	}

	if !session.ExpiresAt.After(s.now().UTC()) {
		return domain.Session{}, domain.ErrUnauthorized
	}

	return session, nil
}

func (s AuthService) createAuthResult(ctx context.Context, user domain.User) (ports.AuthResult, error) {
	expiresAt := s.now().UTC().Add(sessionTTL)
	session, err := s.sessions.Create(ctx, user.ID, expiresAt)
	if err != nil {
		return ports.AuthResult{}, err
	}

	return ports.AuthResult{
		User:      user,
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func normalizeUsername(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizeIdentifier(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizeEmail(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(normalized)
	if err != nil {
		return "", err
	}
	if address.Address != normalized {
		return "", domain.ErrInvalidInput
	}

	return normalized, nil
}

func isValidPassword(password string) bool {
	trimmed := strings.TrimSpace(password)
	return password == trimmed && len(password) >= 8 && len(password) <= 128
}
