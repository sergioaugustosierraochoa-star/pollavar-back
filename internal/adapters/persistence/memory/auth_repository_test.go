package memory

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

type failingRandomReader struct{}

func (failingRandomReader) Read(_ []byte) (int, error) {
	return 0, errors.New("random failed")
}

func TestUserRepositoryCreateAndFind(t *testing.T) {
	repository := NewUserRepository()
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)

	user, err := repository.Create(context.Background(), domain.User{
		Name:      "Admin",
		Username:  "AdminUser",
		Email:     "Admin@Example.com",
		Role:      domain.UserRoleParticipant,
		CreatedAt: now,
		UpdatedAt: now,
	}, domain.UserCredentials{PasswordHash: "hash", UpdatedAt: now})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if user.ID == "" {
		t.Fatal("Create should assign an ID")
	}
	if user.Username != "adminuser" || user.Email != "admin@example.com" {
		t.Fatalf("Create should normalize username and email: %#v", user)
	}

	foundByUsername, credentials, err := repository.FindByIdentifier(context.Background(), " ADMINUSER ")
	if err != nil {
		t.Fatalf("FindByIdentifier username returned error: %v", err)
	}
	if foundByUsername.ID != user.ID || credentials.UserID != user.ID {
		t.Fatal("FindByIdentifier username returned unexpected user or credentials")
	}

	foundByEmail, _, err := repository.FindByIdentifier(context.Background(), "ADMIN@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("FindByIdentifier email returned error: %v", err)
	}
	if foundByEmail.ID != user.ID {
		t.Fatal("FindByIdentifier email returned unexpected user")
	}

	foundByID, err := repository.GetByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if foundByID.ID != user.ID {
		t.Fatal("GetByID returned unexpected user")
	}
}

func TestUserRepositoryErrors(t *testing.T) {
	repository := NewUserRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.Create(ctx, domain.User{}, domain.UserCredentials{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create should return context error, got %v", err)
	}
	if _, _, err := repository.FindByIdentifier(ctx, "user"); !errors.Is(err, context.Canceled) {
		t.Fatalf("FindByIdentifier should return context error, got %v", err)
	}
	if _, err := repository.GetByID(ctx, "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetByID should return context error, got %v", err)
	}

	user := domain.User{Name: "Admin", Username: "admin", Email: "admin@example.com"}
	createdUser, err := repository.Create(context.Background(), user, domain.UserCredentials{PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if _, err := repository.Create(context.Background(), domain.User{Username: "ADMIN", Email: "other@example.com"}, domain.UserCredentials{}); !errors.Is(err, domain.ErrUserAlreadyExists) {
		t.Fatalf("Create should reject duplicate username, got %v", err)
	}
	if _, err := repository.Create(context.Background(), domain.User{Username: "other", Email: "ADMIN@example.com"}, domain.UserCredentials{}); !errors.Is(err, domain.ErrUserAlreadyExists) {
		t.Fatalf("Create should reject duplicate email, got %v", err)
	}
	if _, _, err := repository.FindByIdentifier(context.Background(), "missing"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("FindByIdentifier should return not found, got %v", err)
	}
	if _, err := repository.GetByID(context.Background(), "missing"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("GetByID should return not found, got %v", err)
	}

	repository.byUsername["ghost"] = "missing-user-id"
	if _, _, err := repository.FindByIdentifier(context.Background(), "ghost"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("FindByIdentifier should return not found for stale index, got %v", err)
	}

	if createdUser.ID == "" {
		t.Fatal("created user should have an ID")
	}
}

func TestUserRepositoryCreateReturnsRandomError(t *testing.T) {
	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	_, err := NewUserRepository().Create(context.Background(), domain.User{
		Username: "admin",
		Email:    "admin@example.com",
	}, domain.UserCredentials{})
	if err == nil || !strings.Contains(err.Error(), "random failed") {
		t.Fatalf("Create should return random error, got %v", err)
	}
}

func TestSessionRepositoryCreateAndGet(t *testing.T) {
	repository := NewSessionRepository()
	expiresAt := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)

	session, err := repository.Create(context.Background(), "user-id", expiresAt)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if session.Token == "" || session.UserID != "user-id" || !session.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Create returned unexpected session: %#v", session)
	}

	found, err := repository.Get(context.Background(), session.Token)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if found != session {
		t.Fatalf("Get returned unexpected session: %#v", found)
	}

	secondSession, err := repository.Create(context.Background(), "other-user", expiresAt)
	if err != nil {
		t.Fatalf("Create second session returned error: %v", err)
	}
	if err := repository.DeleteByUserID(context.Background(), "user-id"); err != nil {
		t.Fatalf("DeleteByUserID returned error: %v", err)
	}
	if _, err := repository.Get(context.Background(), session.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Get should reject deleted session, got %v", err)
	}
	if _, err := repository.Get(context.Background(), secondSession.Token); err != nil {
		t.Fatalf("Get should keep other user session, got %v", err)
	}
}

func TestSessionRepositoryErrors(t *testing.T) {
	repository := NewSessionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.Create(ctx, "user-id", time.Now()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create should return context error, got %v", err)
	}
	if _, err := repository.Get(ctx, "token"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Get should return context error, got %v", err)
	}
	if err := repository.DeleteByUserID(ctx, "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("DeleteByUserID should return context error, got %v", err)
	}
	if _, err := repository.Get(context.Background(), "   "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Get should reject blank token, got %v", err)
	}
	if _, err := repository.Get(context.Background(), "missing"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Get should reject missing token, got %v", err)
	}
}

func TestSessionRepositoryCreateReturnsRandomError(t *testing.T) {
	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	_, err := NewSessionRepository().Create(context.Background(), "user-id", time.Now())
	if err == nil || !strings.Contains(err.Error(), "random failed") {
		t.Fatalf("Create should return random error, got %v", err)
	}
}
