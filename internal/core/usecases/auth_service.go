package usecases

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

const sessionTTL = 24 * time.Hour
const defaultPasswordResetTTL = 30 * time.Minute

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)
var passwordResetRandomReader io.Reader = rand.Reader

type AuthService struct {
	users                  ports.UserRepository
	sessions               ports.SessionRepository
	passwordResets         ports.PasswordResetRepository
	hasher                 ports.PasswordHasher
	emailSender            ports.EmailSender
	passwordResetTTL       time.Duration
	passwordResetPublicURL string
	now                    func() time.Time
}

func NewAuthService(users ports.UserRepository, sessions ports.SessionRepository, hasher ports.PasswordHasher) AuthService {
	return AuthService{
		users:            users,
		sessions:         sessions,
		passwordResets:   noopPasswordResetRepository{},
		hasher:           hasher,
		emailSender:      noopEmailSender{},
		passwordResetTTL: defaultPasswordResetTTL,
		now:              time.Now,
	}
}

func NewAuthServiceWithPasswordReset(users ports.UserRepository, sessions ports.SessionRepository, passwordResets ports.PasswordResetRepository, hasher ports.PasswordHasher, emailSender ports.EmailSender, passwordResetTTL time.Duration, passwordResetPublicURL string) AuthService {
	service := NewAuthService(users, sessions, hasher)
	service.passwordResets = passwordResets
	service.emailSender = emailSender
	if passwordResetTTL > 0 {
		service.passwordResetTTL = passwordResetTTL
	}
	service.passwordResetPublicURL = strings.TrimRight(strings.TrimSpace(passwordResetPublicURL), "/")
	return service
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

func (s AuthService) RequestPasswordReset(ctx context.Context, input ports.RequestPasswordResetInput) error {
	identifier := normalizeIdentifier(input.Identifier)
	if identifier == "" {
		return domain.ErrInvalidInput
	}

	user, _, err := s.users.FindByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil
		}
		return err
	}

	token, err := newPasswordResetToken()
	if err != nil {
		return err
	}

	now := s.now().UTC()
	expiresAt := now.Add(s.passwordResetTTL)
	if err := s.passwordResets.DeletePendingByUserID(ctx, user.ID); err != nil {
		return err
	}
	reset, err := s.passwordResets.Create(ctx, domain.PasswordReset{
		UserID:    user.ID,
		TokenHash: hashPasswordResetToken(token),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	})
	if err != nil {
		return err
	}

	return s.emailSender.SendPasswordReset(ctx, ports.PasswordResetEmail{
		ToName:    user.Name,
		ToEmail:   user.Email,
		ResetURL:  s.passwordResetURL(token),
		ExpiresAt: reset.ExpiresAt,
	})
}

func (s AuthService) ResetPassword(ctx context.Context, input ports.ResetPasswordInput) error {
	token := strings.TrimSpace(input.Token)
	if token == "" || !isValidPassword(input.NewPassword) {
		return domain.ErrInvalidInput
	}

	now := s.now().UTC()
	reset, err := s.passwordResets.GetValidByTokenHash(ctx, hashPasswordResetToken(token), now)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.ErrInvalidCredentials
		}
		return err
	}

	user, err := s.users.GetByID(ctx, reset.UserID)
	if err != nil {
		return err
	}
	_, credentials, err := s.users.FindByIdentifier(ctx, user.Email)
	if err != nil {
		return err
	}
	if s.hasher.Compare(input.NewPassword, credentials.PasswordHash) {
		return domain.ErrInvalidInput
	}

	passwordHash, err := s.hasher.Hash(input.NewPassword)
	if err != nil {
		return err
	}
	if err := s.passwordResets.CompletePasswordReset(ctx, reset.ID, domain.UserCredentials{
		UserID:       reset.UserID,
		PasswordHash: passwordHash,
		UpdatedAt:    now,
	}, now); err != nil {
		return err
	}
	return nil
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

func newPasswordResetToken() (string, error) {
	var b [32]byte
	if _, err := io.ReadFull(passwordResetRandomReader, b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func hashPasswordResetToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func (s AuthService) passwordResetURL(token string) string {
	if s.passwordResetPublicURL == "" {
		return fmt.Sprintf("/reset-password?token=%s", url.QueryEscape(token))
	}
	return fmt.Sprintf("%s/reset-password?token=%s", s.passwordResetPublicURL, url.QueryEscape(token))
}

type noopEmailSender struct{}

func (noopEmailSender) SendPasswordReset(context.Context, ports.PasswordResetEmail) error {
	return nil
}

type noopPasswordResetRepository struct{}

func (noopPasswordResetRepository) Create(context.Context, domain.PasswordReset) (domain.PasswordReset, error) {
	return domain.PasswordReset{}, nil
}

func (noopPasswordResetRepository) GetValidByTokenHash(context.Context, string, time.Time) (domain.PasswordReset, error) {
	return domain.PasswordReset{}, domain.ErrInvalidCredentials
}

func (noopPasswordResetRepository) CompletePasswordReset(context.Context, string, domain.UserCredentials, time.Time) error {
	return nil
}

func (noopPasswordResetRepository) DeletePendingByUserID(context.Context, string) error {
	return nil
}
