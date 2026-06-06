package memory

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"pollavar-back/internal/core/domain"
)

var randomReader io.Reader = rand.Reader

type UserRepository struct {
	mu          sync.RWMutex
	users       map[string]domain.User
	credentials map[string]domain.UserCredentials
	byUsername  map[string]string
	byEmail     map[string]string
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:       make(map[string]domain.User),
		credentials: make(map[string]domain.UserCredentials),
		byUsername:  make(map[string]string),
		byEmail:     make(map[string]string),
	}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User, credentials domain.UserCredentials) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	username := strings.ToLower(user.Username)
	email := strings.ToLower(user.Email)
	if _, exists := r.byUsername[username]; exists {
		return domain.User{}, domain.ErrUserAlreadyExists
	}
	if _, exists := r.byEmail[email]; exists {
		return domain.User{}, domain.ErrUserAlreadyExists
	}

	userID, err := newID()
	if err != nil {
		return domain.User{}, err
	}

	user.ID = userID
	user.Username = username
	user.Email = email
	credentials.UserID = user.ID

	r.users[user.ID] = user
	r.credentials[user.ID] = credentials
	r.byUsername[username] = user.ID
	r.byEmail[email] = user.ID

	return user, nil
}

func (r *UserRepository) FindByIdentifier(ctx context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, domain.UserCredentials{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalized := strings.ToLower(strings.TrimSpace(identifier))
	userID, exists := r.byUsername[normalized]
	if !exists {
		userID, exists = r.byEmail[normalized]
	}
	if !exists {
		return domain.User{}, domain.UserCredentials{}, domain.ErrUserNotFound
	}

	user, exists := r.users[userID]
	if !exists {
		return domain.User{}, domain.UserCredentials{}, domain.ErrUserNotFound
	}

	return user, r.credentials[userID], nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return domain.User{}, domain.ErrUserNotFound
	}

	return user, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, user domain.User) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	userID := strings.TrimSpace(user.ID)
	current, exists := r.users[userID]
	if !exists {
		return domain.User{}, domain.ErrUserNotFound
	}
	username := strings.ToLower(strings.TrimSpace(user.Username))
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if existingUserID, exists := r.byUsername[username]; exists && existingUserID != userID {
		return domain.User{}, domain.ErrUserAlreadyExists
	}
	if existingUserID, exists := r.byEmail[email]; exists && existingUserID != userID {
		return domain.User{}, domain.ErrUserAlreadyExists
	}
	delete(r.byUsername, current.Username)
	delete(r.byEmail, current.Email)
	current.Name = strings.TrimSpace(user.Name)
	current.Username = username
	current.Email = email
	current.UpdatedAt = user.UpdatedAt
	r.users[userID] = current
	r.byUsername[username] = userID
	r.byEmail[email] = userID
	return current, nil
}

func (r *UserRepository) UpdateCredentials(ctx context.Context, credentials domain.UserCredentials) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	userID := strings.TrimSpace(credentials.UserID)
	if _, exists := r.users[userID]; !exists {
		return domain.ErrUserNotFound
	}
	credentials.UserID = userID
	r.credentials[userID] = credentials
	return nil
}

type SessionRepository struct {
	mu       sync.RWMutex
	sessions map[string]domain.Session
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{
		sessions: make(map[string]domain.Session),
	}
}

func (r *SessionRepository) Create(ctx context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
	if err := ctx.Err(); err != nil {
		return domain.Session{}, err
	}

	token, err := newToken()
	if err != nil {
		return domain.Session{}, err
	}

	session := domain.Session{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[token] = session

	return session, nil
}

func (r *SessionRepository) Get(ctx context.Context, token string) (domain.Session, error) {
	if err := ctx.Err(); err != nil {
		return domain.Session{}, err
	}
	if strings.TrimSpace(token) == "" {
		return domain.Session{}, domain.ErrUnauthorized
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	session, exists := r.sessions[token]
	if !exists {
		return domain.Session{}, domain.ErrUnauthorized
	}

	return session, nil
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedUserID := strings.TrimSpace(userID)
	for token, session := range r.sessions {
		if session.UserID == normalizedUserID {
			delete(r.sessions, token)
		}
	}
	return nil
}

type PasswordResetRepository struct {
	mu       sync.RWMutex
	users    *UserRepository
	sessions *SessionRepository
	resets   map[string]domain.PasswordReset
}

func NewPasswordResetRepository(users *UserRepository, sessions *SessionRepository) *PasswordResetRepository {
	return &PasswordResetRepository{
		users:    users,
		sessions: sessions,
		resets:   make(map[string]domain.PasswordReset),
	}
}

func (r *PasswordResetRepository) Create(ctx context.Context, reset domain.PasswordReset) (domain.PasswordReset, error) {
	if err := ctx.Err(); err != nil {
		return domain.PasswordReset{}, err
	}
	resetID, err := newID()
	if err != nil {
		return domain.PasswordReset{}, err
	}
	reset.ID = resetID

	r.mu.Lock()
	defer r.mu.Unlock()
	r.resets[reset.ID] = reset
	return reset, nil
}

func (r *PasswordResetRepository) GetValidByTokenHash(ctx context.Context, tokenHash string, now time.Time) (domain.PasswordReset, error) {
	if err := ctx.Err(); err != nil {
		return domain.PasswordReset{}, err
	}
	normalizedHash := strings.TrimSpace(tokenHash)
	if normalizedHash == "" {
		return domain.PasswordReset{}, domain.ErrInvalidCredentials
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, reset := range r.resets {
		if reset.TokenHash == normalizedHash && reset.UsedAt == nil && reset.ExpiresAt.After(now) {
			return reset, nil
		}
	}
	return domain.PasswordReset{}, domain.ErrInvalidCredentials
}

func (r *PasswordResetRepository) CompletePasswordReset(ctx context.Context, id string, credentials domain.UserCredentials, usedAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	normalizedID := strings.TrimSpace(id)
	normalizedUserID := strings.TrimSpace(credentials.UserID)

	r.users.mu.Lock()
	defer r.users.mu.Unlock()
	r.sessions.mu.Lock()
	defer r.sessions.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()

	reset, exists := r.resets[normalizedID]
	if !exists || reset.UsedAt != nil || reset.UserID != normalizedUserID {
		return domain.ErrInvalidCredentials
	}
	if _, exists := r.users.users[normalizedUserID]; !exists {
		return domain.ErrUserNotFound
	}

	usedAt = usedAt.UTC()
	reset.UsedAt = &usedAt
	r.resets[normalizedID] = reset
	credentials.UserID = normalizedUserID
	r.users.credentials[normalizedUserID] = credentials
	for token, session := range r.sessions.sessions {
		if session.UserID == normalizedUserID {
			delete(r.sessions.sessions, token)
		}
	}
	return nil
}

func (r *PasswordResetRepository) DeletePendingByUserID(ctx context.Context, userID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	normalizedUserID := strings.TrimSpace(userID)
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, reset := range r.resets {
		if reset.UserID == normalizedUserID && reset.UsedAt == nil {
			delete(r.resets, id)
		}
	}
	return nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := io.ReadFull(randomReader, b[:]); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func newToken() (string, error) {
	var b [32]byte
	if _, err := io.ReadFull(randomReader, b[:]); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
