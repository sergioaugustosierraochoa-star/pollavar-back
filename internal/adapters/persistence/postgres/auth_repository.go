package postgres

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var authRandomReader io.Reader = rand.Reader

type Row interface {
	Scan(dest ...any) error
}

type AuthQueryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) Row
}

type UserRepository struct {
	db AuthQueryer
}

func NewUserRepository(db AuthQueryer) UserRepository {
	return UserRepository{db: db}
}

func (r UserRepository) Create(ctx context.Context, user domain.User, credentials domain.UserCredentials) (domain.User, error) {
	createdUser, err := scanUser(r.db.QueryRow(ctx, createUserQuery,
		user.Name,
		strings.ToLower(user.Username),
		strings.ToLower(user.Email),
		credentials.PasswordHash,
		string(user.Role),
		user.CreatedAt,
		user.UpdatedAt,
	))
	if err != nil {
		return domain.User{}, mapCreateUserError(err)
	}

	return createdUser, nil
}

func (r UserRepository) FindByIdentifier(ctx context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
	var user domain.User
	var credentials domain.UserCredentials

	err := r.db.QueryRow(ctx, userByIdentifierQuery, strings.ToLower(strings.TrimSpace(identifier))).Scan(
		&user.ID,
		&user.Name,
		&user.Username,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&credentials.PasswordHash,
		&credentials.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.UserCredentials{}, domain.ErrUserNotFound
		}

		return domain.User{}, domain.UserCredentials{}, err
	}

	credentials.UserID = user.ID
	return user, credentials, nil
}

func (r UserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	user, err := scanUser(r.db.QueryRow(ctx, userByIDQuery, strings.TrimSpace(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, err
	}

	return user, nil
}

func (r UserRepository) UpdateProfile(ctx context.Context, user domain.User) (domain.User, error) {
	updatedUser, err := scanUser(r.db.QueryRow(ctx, updateProfileQuery,
		user.ID,
		user.Name,
		strings.ToLower(user.Username),
		strings.ToLower(user.Email),
		user.UpdatedAt,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, mapCreateUserError(err)
	}

	return updatedUser, nil
}

func (r UserRepository) UpdateCredentials(ctx context.Context, credentials domain.UserCredentials) error {
	err := r.db.QueryRow(ctx, updateCredentialsQuery,
		credentials.UserID,
		credentials.PasswordHash,
		credentials.UpdatedAt,
	).Scan(&credentials.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}

		return err
	}

	return nil
}

type SessionRepository struct {
	db AuthQueryer
}

func NewSessionRepository(db AuthQueryer) SessionRepository {
	return SessionRepository{db: db}
}

func (r SessionRepository) Create(ctx context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
	token, err := newAuthToken()
	if err != nil {
		return domain.Session{}, err
	}

	return scanSession(r.db.QueryRow(ctx, createSessionQuery, token, userID, expiresAt))
}

func (r SessionRepository) Get(ctx context.Context, token string) (domain.Session, error) {
	normalizedToken := strings.TrimSpace(token)
	if normalizedToken == "" {
		return domain.Session{}, domain.ErrUnauthorized
	}

	session, err := scanSession(r.db.QueryRow(ctx, sessionByTokenQuery, normalizedToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrUnauthorized
		}

		return domain.Session{}, err
	}

	return session, nil
}

func (r SessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	err := r.db.QueryRow(ctx, deleteSessionsByUserIDQuery, strings.TrimSpace(userID)).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		return err
	}

	return nil
}

func scanUser(row Row) (domain.User, error) {
	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Username,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func scanSession(row Row) (domain.Session, error) {
	var session domain.Session
	err := row.Scan(&session.Token, &session.UserID, &session.ExpiresAt)
	if err != nil {
		return domain.Session{}, err
	}

	return session, nil
}

func mapCreateUserError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrUserAlreadyExists
	}

	return err
}

func newAuthToken() (string, error) {
	var b [32]byte
	if _, err := io.ReadFull(authRandomReader, b[:]); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

const createUserQuery = `
INSERT INTO users (name, username, email, password_hash, role, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id::text, name, username, email, role, created_at, updated_at
`

const userByIdentifierQuery = `
SELECT
    id::text,
    name,
    username,
    email,
    role,
    created_at,
    updated_at,
    password_hash,
    updated_at
FROM users
WHERE username = $1 OR email = $1
LIMIT 1
`

const userByIDQuery = `
SELECT id::text, name, username, email, role, created_at, updated_at
FROM users
WHERE id = $1
`

const updateProfileQuery = `
UPDATE users
SET name = $2, username = $3, email = $4, updated_at = $5
WHERE id = $1
RETURNING id::text, name, username, email, role, created_at, updated_at
`

const updateCredentialsQuery = `
UPDATE users
SET password_hash = $2, updated_at = $3
WHERE id = $1
RETURNING id::text
`

const createSessionQuery = `
INSERT INTO sessions (token, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING token, user_id::text, expires_at
`

const sessionByTokenQuery = `
SELECT token, user_id::text, expires_at
FROM sessions
WHERE token = $1
`

const deleteSessionsByUserIDQuery = `
WITH deleted AS (
    DELETE FROM sessions
    WHERE user_id = $1
    RETURNING user_id::text
)
SELECT COALESCE((SELECT user_id FROM deleted LIMIT 1), $1::text)
`
