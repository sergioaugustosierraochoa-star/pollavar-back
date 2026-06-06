package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type failingAuthRandomReader struct{}

func (failingAuthRandomReader) Read(_ []byte) (int, error) {
	return 0, errors.New("random failed")
}

func TestUserRepositoryCreateMapsUser(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	db := &fakeAuthQueryer{row: authRow("user-id", "Admin", "admin", "admin@example.com", domain.UserRoleParticipant, false, now, now)}

	user, err := NewUserRepository(db).Create(context.Background(), domain.User{
		Name:      "Admin",
		Username:  "Admin",
		Email:     "Admin@Example.com",
		Role:      domain.UserRoleParticipant,
		CreatedAt: now,
		UpdatedAt: now,
	}, domain.UserCredentials{PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if user.ID != "user-id" || user.Username != "admin" || user.Email != "admin@example.com" {
		t.Fatalf("Create returned unexpected user: %#v", user)
	}
	if !strings.Contains(db.query, "INSERT INTO users") {
		t.Fatalf("Create query = %q, want insert users", db.query)
	}
	if len(db.args) != 8 || db.args[1] != "admin" || db.args[2] != "admin@example.com" || db.args[3] != "hash" || db.args[5] != false {
		t.Fatalf("Create args = %#v", db.args)
	}
}

func TestUserRepositoryCreateErrors(t *testing.T) {
	duplicateErr := &pgconn.PgError{Code: "23505"}
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "duplicate", rowErr: duplicateErr, wantErr: domain.ErrUserAlreadyExists},
		{name: "generic", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeAuthQueryer{row: fakeAuthRow{err: tt.rowErr}}

			_, err := NewUserRepository(db).Create(context.Background(), domain.User{}, domain.UserCredentials{})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUserRepositoryFindByIdentifierMapsUserAndCredentials(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	db := &fakeAuthQueryer{row: authRow(
		"user-id",
		"Admin",
		"admin",
		"admin@example.com",
		domain.UserRoleParticipant,
		true,
		now,
		now,
		"hash",
		now,
	)}

	user, credentials, err := NewUserRepository(db).FindByIdentifier(context.Background(), " Admin@Example.com ")
	if err != nil {
		t.Fatalf("FindByIdentifier returned error: %v", err)
	}

	if user.ID != "user-id" || !user.MustChangePassword || credentials.UserID != "user-id" || credentials.PasswordHash != "hash" {
		t.Fatalf("FindByIdentifier returned unexpected data: %#v %#v", user, credentials)
	}
	if !strings.Contains(db.query, "WHERE username = $1 OR email = $1") {
		t.Fatalf("FindByIdentifier query = %q", db.query)
	}
	if len(db.args) != 1 || db.args[0] != "admin@example.com" {
		t.Fatalf("FindByIdentifier args = %#v", db.args)
	}
}

func TestUserRepositoryFindByIdentifierErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrUserNotFound},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeAuthQueryer{row: fakeAuthRow{err: tt.rowErr}}

			_, _, err := NewUserRepository(db).FindByIdentifier(context.Background(), "missing")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUserRepositoryGetByIDMapsUser(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	db := &fakeAuthQueryer{row: authRow("user-id", "Admin", "admin", "admin@example.com", domain.UserRoleParticipant, false, now, now)}

	user, err := NewUserRepository(db).GetByID(context.Background(), " user-id ")
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}

	if user.ID != "user-id" || user.Role != domain.UserRoleParticipant {
		t.Fatalf("GetByID returned unexpected user: %#v", user)
	}
	if !strings.Contains(db.query, "WHERE id = $1") {
		t.Fatalf("GetByID query = %q", db.query)
	}
	if len(db.args) != 1 || db.args[0] != "user-id" {
		t.Fatalf("GetByID args = %#v", db.args)
	}
}

func TestUserRepositoryGetByIDErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrUserNotFound},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeAuthQueryer{row: fakeAuthRow{err: tt.rowErr}}

			_, err := NewUserRepository(db).GetByID(context.Background(), "missing")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSessionRepositoryCreateMapsSession(t *testing.T) {
	expiresAt := time.Date(2026, time.May, 28, 1, 0, 0, 0, time.UTC)
	db := &fakeAuthQueryer{row: authRow("token", "user-id", expiresAt)}

	session, err := NewSessionRepository(db).Create(context.Background(), "user-id", expiresAt)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if session.Token != "token" || session.UserID != "user-id" || !session.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Create returned unexpected session: %#v", session)
	}
	if !strings.Contains(db.query, "INSERT INTO sessions") {
		t.Fatalf("Create query = %q, want insert sessions", db.query)
	}
	if len(db.args) != 3 || db.args[0] == "" || db.args[1] != "user-id" || db.args[2] != expiresAt {
		t.Fatalf("Create args = %#v", db.args)
	}
}

func TestSessionRepositoryCreateErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	db := &fakeAuthQueryer{row: fakeAuthRow{err: queryErr}}

	_, err := NewSessionRepository(db).Create(context.Background(), "user-id", time.Now())
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want query error", err)
	}
}

func TestSessionRepositoryCreateReturnsRandomError(t *testing.T) {
	previousReader := authRandomReader
	authRandomReader = failingAuthRandomReader{}
	t.Cleanup(func() {
		authRandomReader = previousReader
	})

	_, err := NewSessionRepository(&fakeAuthQueryer{}).Create(context.Background(), "user-id", time.Now())
	if err == nil || !strings.Contains(err.Error(), "random failed") {
		t.Fatalf("Create should return random error, got %v", err)
	}
}

func TestSessionRepositoryGetMapsSession(t *testing.T) {
	expiresAt := time.Date(2026, time.May, 28, 1, 0, 0, 0, time.UTC)
	db := &fakeAuthQueryer{row: authRow("token", "user-id", expiresAt)}

	session, err := NewSessionRepository(db).Get(context.Background(), " token ")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}

	if session.Token != "token" || session.UserID != "user-id" || !session.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Get returned unexpected session: %#v", session)
	}
	if !strings.Contains(db.query, "WHERE token = $1") {
		t.Fatalf("Get query = %q", db.query)
	}
	if len(db.args) != 1 || db.args[0] != "token" {
		t.Fatalf("Get args = %#v", db.args)
	}
}

func TestSessionRepositoryGetErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		token   string
		rowErr  error
		wantErr error
	}{
		{name: "blank token", token: "   ", wantErr: domain.ErrUnauthorized},
		{name: "not found", token: "missing", rowErr: pgx.ErrNoRows, wantErr: domain.ErrUnauthorized},
		{name: "query error", token: "token", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeAuthQueryer{row: fakeAuthRow{err: tt.rowErr}}

			_, err := NewSessionRepository(db).Get(context.Background(), tt.token)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSessionRepositoryDeleteByUserID(t *testing.T) {
	db := &fakeAuthQueryer{row: authRow("user-id")}

	err := NewSessionRepository(db).DeleteByUserID(context.Background(), " user-id ")
	if err != nil {
		t.Fatalf("DeleteByUserID returned error: %v", err)
	}
	if !strings.Contains(db.query, "DELETE FROM sessions") || !strings.Contains(db.query, "WHERE user_id = $1") {
		t.Fatalf("DeleteByUserID query = %q, want delete sessions by user", db.query)
	}
	if len(db.args) != 1 || db.args[0] != "user-id" {
		t.Fatalf("DeleteByUserID args = %#v", db.args)
	}
}

func TestSessionRepositoryDeleteByUserIDIgnoresMissingRows(t *testing.T) {
	db := &fakeAuthQueryer{row: fakeAuthRow{err: pgx.ErrNoRows}}

	err := NewSessionRepository(db).DeleteByUserID(context.Background(), "missing-user")
	if err != nil {
		t.Fatalf("DeleteByUserID should ignore missing rows, got %v", err)
	}
}

type fakeAuthQueryer struct {
	query string
	args  []any
	row   Row
}

func (f *fakeAuthQueryer) QueryRow(_ context.Context, query string, args ...any) Row {
	f.query = query
	f.args = args
	return f.row
}

type fakeAuthRow struct {
	values []any
	err    error
}

func authRow(values ...any) fakeAuthRow {
	return fakeAuthRow{values: values}
}

func (f fakeAuthRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}

	for i := range dest {
		assignAuthValue(dest[i], f.values[i])
	}

	return nil
}

func assignAuthValue(dest any, value any) {
	switch target := dest.(type) {
	case *string:
		*target = value.(string)
	case *domain.UserRole:
		*target = value.(domain.UserRole)
	case *bool:
		*target = value.(bool)
	case *time.Time:
		*target = value.(time.Time)
	default:
		panic("unsupported destination")
	}
}
