package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type userRepositoryStub struct {
	create        func(context.Context, domain.User, domain.UserCredentials) (domain.User, error)
	find          func(context.Context, string) (domain.User, domain.UserCredentials, error)
	get           func(context.Context, string) (domain.User, error)
	updateProfile func(context.Context, domain.User) (domain.User, error)
	update        func(context.Context, domain.UserCredentials) error
}

func (s userRepositoryStub) Create(ctx context.Context, user domain.User, credentials domain.UserCredentials) (domain.User, error) {
	return s.create(ctx, user, credentials)
}

func (s userRepositoryStub) FindByIdentifier(ctx context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
	return s.find(ctx, identifier)
}

func (s userRepositoryStub) GetByID(ctx context.Context, id string) (domain.User, error) {
	return s.get(ctx, id)
}

func (s userRepositoryStub) UpdateProfile(ctx context.Context, user domain.User) (domain.User, error) {
	if s.updateProfile == nil {
		return domain.User{}, errors.New("unexpected update profile")
	}
	return s.updateProfile(ctx, user)
}

func (s userRepositoryStub) UpdateCredentials(ctx context.Context, credentials domain.UserCredentials) error {
	return s.update(ctx, credentials)
}

type sessionRepositoryStub struct {
	create       func(context.Context, string, time.Time) (domain.Session, error)
	get          func(context.Context, string) (domain.Session, error)
	deleteByUser func(context.Context, string) error
}

func (s sessionRepositoryStub) Create(ctx context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
	return s.create(ctx, userID, expiresAt)
}

func (s sessionRepositoryStub) Get(ctx context.Context, token string) (domain.Session, error) {
	return s.get(ctx, token)
}

func (s sessionRepositoryStub) DeleteByUserID(ctx context.Context, userID string) error {
	return s.deleteByUser(ctx, userID)
}

type passwordResetRepositoryStub struct {
	create          func(context.Context, domain.PasswordReset) (domain.PasswordReset, error)
	getValid        func(context.Context, string, time.Time) (domain.PasswordReset, error)
	complete        func(context.Context, string, domain.UserCredentials, time.Time) error
	deletePendingBy func(context.Context, string) error
}

func (s passwordResetRepositoryStub) Create(ctx context.Context, reset domain.PasswordReset) (domain.PasswordReset, error) {
	if s.create == nil {
		return domain.PasswordReset{}, errors.New("unexpected create password reset")
	}
	return s.create(ctx, reset)
}

func (s passwordResetRepositoryStub) GetValidByTokenHash(ctx context.Context, tokenHash string, now time.Time) (domain.PasswordReset, error) {
	if s.getValid == nil {
		return domain.PasswordReset{}, errors.New("unexpected get password reset")
	}
	return s.getValid(ctx, tokenHash, now)
}

func (s passwordResetRepositoryStub) CompletePasswordReset(ctx context.Context, resetID string, credentials domain.UserCredentials, usedAt time.Time) error {
	if s.complete == nil {
		return errors.New("unexpected complete password reset")
	}
	return s.complete(ctx, resetID, credentials, usedAt)
}

func (s passwordResetRepositoryStub) DeletePendingByUserID(ctx context.Context, userID string) error {
	if s.deletePendingBy == nil {
		return errors.New("unexpected delete pending password resets")
	}
	return s.deletePendingBy(ctx, userID)
}

type passwordHasherStub struct {
	hash        string
	hashErr     error
	comparePass bool
	compare     func(string, string) bool
}

func (s passwordHasherStub) Hash(string) (string, error) {
	return s.hash, s.hashErr
}

func (s passwordHasherStub) Compare(password string, encodedHash string) bool {
	if s.compare != nil {
		return s.compare(password, encodedHash)
	}
	return s.comparePass
}

func TestAuthServiceRegister(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var createdUser domain.User
	var createdCredentials domain.UserCredentials

	service := NewAuthService(userRepositoryStub{
		create: func(_ context.Context, user domain.User, credentials domain.UserCredentials) (domain.User, error) {
			createdUser = user
			createdCredentials = credentials
			user.ID = "user-id"
			return user, nil
		},
	}, sessionRepositoryStub{
		create: func(_ context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
			return domain.Session{Token: "token", UserID: userID, ExpiresAt: expiresAt}, nil
		},
	}, passwordHasherStub{hash: "hash"})
	service.now = func() time.Time { return now }

	result, err := service.Register(context.Background(), ports.RegisterUserInput{
		Name:     " Admin Mundial ",
		Username: "Admin.Mundial",
		Email:    "ADMIN@example.com",
		Password: "supersecret",
	})
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if result.Token != "token" || result.User.ID != "user-id" {
		t.Fatalf("Register returned unexpected result: %#v", result)
	}
	if createdUser.Name != "Admin Mundial" || createdUser.Username != "admin.mundial" || createdUser.Email != "admin@example.com" {
		t.Fatalf("Register did not normalize user: %#v", createdUser)
	}
	if createdUser.Role != domain.UserRoleParticipant || !createdUser.CreatedAt.Equal(now) || !createdUser.UpdatedAt.Equal(now) {
		t.Fatalf("Register assigned unexpected user metadata: %#v", createdUser)
	}
	if createdCredentials.PasswordHash != "hash" || !createdCredentials.UpdatedAt.Equal(now) {
		t.Fatalf("Register stored unexpected credentials: %#v", createdCredentials)
	}
	if !result.ExpiresAt.Equal(now.Add(sessionTTL)) {
		t.Fatalf("Register returned unexpected expiration: %s", result.ExpiresAt)
	}
}

func TestAuthServiceRegisterErrors(t *testing.T) {
	baseUsers := userRepositoryStub{
		create: func(_ context.Context, user domain.User, _ domain.UserCredentials) (domain.User, error) {
			user.ID = "user-id"
			return user, nil
		},
	}
	baseSessions := sessionRepositoryStub{
		create: func(_ context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
			return domain.Session{Token: "token", UserID: userID, ExpiresAt: expiresAt}, nil
		},
	}

	tests := []struct {
		name    string
		input   ports.RegisterUserInput
		service AuthService
		wantErr error
	}{
		{
			name:    "invalid email",
			input:   ports.RegisterUserInput{Name: "Admin", Username: "admin", Email: "not-an-email", Password: "supersecret"},
			service: NewAuthService(baseUsers, baseSessions, passwordHasherStub{hash: "hash"}),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "display email rejected",
			input:   ports.RegisterUserInput{Name: "Admin", Username: "admin", Email: "Admin <admin@example.com>", Password: "supersecret"},
			service: NewAuthService(baseUsers, baseSessions, passwordHasherStub{hash: "hash"}),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "invalid fields",
			input:   ports.RegisterUserInput{Name: "", Username: "ad", Email: "admin@example.com", Password: "short"},
			service: NewAuthService(baseUsers, baseSessions, passwordHasherStub{hash: "hash"}),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "hasher error",
			input:   ports.RegisterUserInput{Name: "Admin", Username: "admin", Email: "admin@example.com", Password: "supersecret"},
			service: NewAuthService(baseUsers, baseSessions, passwordHasherStub{hashErr: errors.New("hash failed")}),
			wantErr: errors.New("hash failed"),
		},
		{
			name:  "repository error",
			input: ports.RegisterUserInput{Name: "Admin", Username: "admin", Email: "admin@example.com", Password: "supersecret"},
			service: NewAuthService(userRepositoryStub{
				create: func(context.Context, domain.User, domain.UserCredentials) (domain.User, error) {
					return domain.User{}, domain.ErrUserAlreadyExists
				},
			}, baseSessions, passwordHasherStub{hash: "hash"}),
			wantErr: domain.ErrUserAlreadyExists,
		},
		{
			name:  "session error",
			input: ports.RegisterUserInput{Name: "Admin", Username: "admin", Email: "admin@example.com", Password: "supersecret"},
			service: NewAuthService(baseUsers, sessionRepositoryStub{
				create: func(context.Context, string, time.Time) (domain.Session, error) {
					return domain.Session{}, errors.New("session failed")
				},
			}, passwordHasherStub{hash: "hash"}),
			wantErr: errors.New("session failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.Register(context.Background(), tt.input)
			if err == nil || err.Error() != tt.wantErr.Error() {
				t.Fatalf("Register error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAuthServiceLogin(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	service := NewAuthService(userRepositoryStub{
		find: func(_ context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
			if identifier != "admin@example.com" {
				t.Fatalf("Login did not normalize identifier: %s", identifier)
			}
			return domain.User{ID: "user-id", Username: "admin"}, domain.UserCredentials{UserID: "user-id", PasswordHash: "hash"}, nil
		},
	}, sessionRepositoryStub{
		create: func(_ context.Context, userID string, expiresAt time.Time) (domain.Session, error) {
			return domain.Session{Token: "token", UserID: userID, ExpiresAt: expiresAt}, nil
		},
	}, passwordHasherStub{comparePass: true})
	service.now = func() time.Time { return now }

	result, err := service.Login(context.Background(), ports.LoginInput{
		Identifier: " ADMIN@example.com ",
		Password:   "supersecret",
	})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if result.Token != "token" || result.User.ID != "user-id" || !result.ExpiresAt.Equal(now.Add(sessionTTL)) {
		t.Fatalf("Login returned unexpected result: %#v", result)
	}
}

func TestAuthServiceLoginErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   ports.LoginInput
		service AuthService
		wantErr error
	}{
		{
			name:    "blank identifier",
			input:   ports.LoginInput{Identifier: " ", Password: "supersecret"},
			service: NewAuthService(userRepositoryStub{}, sessionRepositoryStub{}, passwordHasherStub{}),
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:    "blank password",
			input:   ports.LoginInput{Identifier: "admin", Password: ""},
			service: NewAuthService(userRepositoryStub{}, sessionRepositoryStub{}, passwordHasherStub{}),
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:  "not found is invalid credentials",
			input: ports.LoginInput{Identifier: "admin", Password: "supersecret"},
			service: NewAuthService(userRepositoryStub{
				find: func(context.Context, string) (domain.User, domain.UserCredentials, error) {
					return domain.User{}, domain.UserCredentials{}, domain.ErrUserNotFound
				},
			}, sessionRepositoryStub{}, passwordHasherStub{}),
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:  "repository error",
			input: ports.LoginInput{Identifier: "admin", Password: "supersecret"},
			service: NewAuthService(userRepositoryStub{
				find: func(context.Context, string) (domain.User, domain.UserCredentials, error) {
					return domain.User{}, domain.UserCredentials{}, errors.New("repository failed")
				},
			}, sessionRepositoryStub{}, passwordHasherStub{}),
			wantErr: errors.New("repository failed"),
		},
		{
			name:  "wrong password",
			input: ports.LoginInput{Identifier: "admin", Password: "supersecret"},
			service: NewAuthService(userRepositoryStub{
				find: func(context.Context, string) (domain.User, domain.UserCredentials, error) {
					return domain.User{ID: "user-id"}, domain.UserCredentials{PasswordHash: "hash"}, nil
				},
			}, sessionRepositoryStub{}, passwordHasherStub{comparePass: false}),
			wantErr: domain.ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.Login(context.Background(), tt.input)
			if err == nil || err.Error() != tt.wantErr.Error() {
				t.Fatalf("Login error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAuthServiceProfile(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	service := NewAuthService(userRepositoryStub{
		get: func(_ context.Context, id string) (domain.User, error) {
			if id != "user-id" {
				t.Fatalf("Profile requested unexpected user id: %s", id)
			}
			return domain.User{ID: id, Username: "admin"}, nil
		},
	}, sessionRepositoryStub{
		get: func(_ context.Context, token string) (domain.Session, error) {
			if token != "token" {
				t.Fatalf("Profile requested unexpected token: %s", token)
			}
			return domain.Session{Token: token, UserID: "user-id", ExpiresAt: now.Add(time.Hour)}, nil
		},
	}, passwordHasherStub{})
	service.now = func() time.Time { return now }

	user, err := service.Profile(context.Background(), " token ")
	if err != nil {
		t.Fatalf("Profile returned error: %v", err)
	}
	if user.ID != "user-id" {
		t.Fatalf("Profile returned unexpected user: %#v", user)
	}
}

func TestAuthServiceProfileErrors(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		service AuthService
		wantErr error
	}{
		{
			name: "unauthorized session",
			service: NewAuthService(userRepositoryStub{}, sessionRepositoryStub{
				get: func(context.Context, string) (domain.Session, error) {
					return domain.Session{}, domain.ErrUnauthorized
				},
			}, passwordHasherStub{}),
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "session repository error",
			service: NewAuthService(userRepositoryStub{}, sessionRepositoryStub{
				get: func(context.Context, string) (domain.Session, error) {
					return domain.Session{}, errors.New("session failed")
				},
			}, passwordHasherStub{}),
			wantErr: errors.New("session failed"),
		},
		{
			name: "expired session",
			service: NewAuthService(userRepositoryStub{}, sessionRepositoryStub{
				get: func(context.Context, string) (domain.Session, error) {
					return domain.Session{UserID: "user-id", ExpiresAt: now.Add(-time.Second)}, nil
				},
			}, passwordHasherStub{}),
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "user repository error",
			service: NewAuthService(userRepositoryStub{
				get: func(context.Context, string) (domain.User, error) {
					return domain.User{}, domain.ErrUserNotFound
				},
			}, sessionRepositoryStub{
				get: func(context.Context, string) (domain.Session, error) {
					return domain.Session{UserID: "user-id", ExpiresAt: now.Add(time.Hour)}, nil
				},
			}, passwordHasherStub{}),
			wantErr: domain.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.service.now = func() time.Time { return now }
			_, err := tt.service.Profile(context.Background(), "token")
			if err == nil || err.Error() != tt.wantErr.Error() {
				t.Fatalf("Profile error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAuthServiceUpdateProfile(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var updatedUser domain.User
	service := NewAuthService(userRepositoryStub{
		get: func(_ context.Context, id string) (domain.User, error) {
			return domain.User{ID: id, Name: "Old", Username: "old", Email: "old@example.com", Role: domain.UserRoleParticipant, CreatedAt: now.Add(-time.Hour)}, nil
		},
		updateProfile: func(_ context.Context, user domain.User) (domain.User, error) {
			updatedUser = user
			return user, nil
		},
	}, sessionRepositoryStub{
		get: func(context.Context, string) (domain.Session, error) {
			return domain.Session{Token: "token", UserID: "user-id", ExpiresAt: now.Add(time.Hour)}, nil
		},
	}, passwordHasherStub{})
	service.now = func() time.Time { return now }

	user, err := service.UpdateProfile(context.Background(), ports.UpdateProfileInput{
		Token:    " token ",
		Name:     " Nuevo Nombre ",
		Username: "Nuevo.User",
		Email:    "NUEVO@example.com",
	})
	if err != nil {
		t.Fatalf("UpdateProfile returned error: %v", err)
	}
	if user.Username != "nuevo.user" || user.Email != "nuevo@example.com" || user.Name != "Nuevo Nombre" {
		t.Fatalf("UpdateProfile returned unexpected user: %#v", user)
	}
	if updatedUser.ID != "user-id" || !updatedUser.UpdatedAt.Equal(now) {
		t.Fatalf("UpdateProfile stored unexpected user: %#v", updatedUser)
	}
}

func TestAuthServiceChangePassword(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var updatedCredentials domain.UserCredentials
	var deletedSessionsUserID string
	service := NewAuthService(userRepositoryStub{
		get: func(_ context.Context, id string) (domain.User, error) {
			if id != "user-id" {
				t.Fatalf("ChangePassword requested unexpected user id: %s", id)
			}
			return domain.User{ID: id, Email: "user@example.com"}, nil
		},
		find: func(_ context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
			if identifier != "user@example.com" {
				t.Fatalf("ChangePassword requested unexpected identifier: %s", identifier)
			}
			return domain.User{ID: "user-id"}, domain.UserCredentials{UserID: "user-id", PasswordHash: "old-hash"}, nil
		},
		update: func(_ context.Context, credentials domain.UserCredentials) error {
			updatedCredentials = credentials
			return nil
		},
	}, sessionRepositoryStub{
		get: func(_ context.Context, token string) (domain.Session, error) {
			if token != "token" {
				t.Fatalf("ChangePassword requested unexpected token: %s", token)
			}
			return domain.Session{Token: token, UserID: "user-id", ExpiresAt: now.Add(time.Hour)}, nil
		},
		deleteByUser: func(_ context.Context, userID string) error {
			deletedSessionsUserID = userID
			return nil
		},
	}, passwordHasherStub{
		hash: "new-hash",
		compare: func(password string, encodedHash string) bool {
			return password == "old-password" && encodedHash == "old-hash"
		},
	})
	service.now = func() time.Time { return now }

	err := service.ChangePassword(context.Background(), ports.ChangePasswordInput{
		Token:           " token ",
		CurrentPassword: "old-password",
		NewPassword:     "new-password",
	})
	if err != nil {
		t.Fatalf("ChangePassword returned error: %v", err)
	}
	if updatedCredentials.UserID != "user-id" || updatedCredentials.PasswordHash != "new-hash" || !updatedCredentials.UpdatedAt.Equal(now) {
		t.Fatalf("ChangePassword stored unexpected credentials: %#v", updatedCredentials)
	}
	if deletedSessionsUserID != "user-id" {
		t.Fatalf("ChangePassword deleted sessions for %q, want user-id", deletedSessionsUserID)
	}
}

func TestAuthServiceChangePasswordRejectsInvalidCurrentPassword(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	service := NewAuthService(userRepositoryStub{
		get: func(context.Context, string) (domain.User, error) {
			return domain.User{ID: "user-id", Email: "user@example.com"}, nil
		},
		find: func(context.Context, string) (domain.User, domain.UserCredentials, error) {
			return domain.User{ID: "user-id"}, domain.UserCredentials{UserID: "user-id", PasswordHash: "old-hash"}, nil
		},
		update: func(context.Context, domain.UserCredentials) error {
			t.Fatal("ChangePassword should not update credentials")
			return nil
		},
	}, sessionRepositoryStub{
		get: func(context.Context, string) (domain.Session, error) {
			return domain.Session{Token: "token", UserID: "user-id", ExpiresAt: now.Add(time.Hour)}, nil
		},
		deleteByUser: func(context.Context, string) error {
			t.Fatal("ChangePassword should not delete sessions")
			return nil
		},
	}, passwordHasherStub{comparePass: false})
	service.now = func() time.Time { return now }

	err := service.ChangePassword(context.Background(), ports.ChangePasswordInput{
		Token:           "token",
		CurrentPassword: "wrong-password",
		NewPassword:     "new-password",
	})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("ChangePassword error = %v, want %v", err, domain.ErrInvalidCredentials)
	}
}

func TestAuthServiceResetPasswordCompletesAtomically(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var completedResetID string
	var completedCredentials domain.UserCredentials
	var completedUsedAt time.Time
	service := NewAuthServiceWithPasswordReset(userRepositoryStub{
		get: func(_ context.Context, id string) (domain.User, error) {
			if id != "user-id" {
				t.Fatalf("ResetPassword requested unexpected user id: %s", id)
			}
			return domain.User{ID: id, Email: "user@example.com"}, nil
		},
		find: func(_ context.Context, identifier string) (domain.User, domain.UserCredentials, error) {
			if identifier != "user@example.com" {
				t.Fatalf("ResetPassword requested unexpected identifier: %s", identifier)
			}
			return domain.User{ID: "user-id"}, domain.UserCredentials{UserID: "user-id", PasswordHash: "old-hash"}, nil
		},
		update: func(context.Context, domain.UserCredentials) error {
			t.Fatal("ResetPassword should complete credentials through password reset repository")
			return nil
		},
	}, sessionRepositoryStub{
		deleteByUser: func(context.Context, string) error {
			t.Fatal("ResetPassword should delete sessions through password reset repository")
			return nil
		},
	}, passwordResetRepositoryStub{
		getValid: func(_ context.Context, tokenHash string, requestedAt time.Time) (domain.PasswordReset, error) {
			if tokenHash == "" || !requestedAt.Equal(now) {
				t.Fatalf("GetValidByTokenHash received %q/%s", tokenHash, requestedAt)
			}
			return domain.PasswordReset{ID: "reset-id", UserID: "user-id", ExpiresAt: now.Add(time.Minute)}, nil
		},
		complete: func(_ context.Context, resetID string, credentials domain.UserCredentials, usedAt time.Time) error {
			completedResetID = resetID
			completedCredentials = credentials
			completedUsedAt = usedAt
			return nil
		},
	}, passwordHasherStub{
		hash: "new-hash",
		compare: func(password string, encodedHash string) bool {
			return password == "old-password" && encodedHash == "old-hash"
		},
	}, noopEmailSender{}, time.Minute, "http://localhost:3001")
	service.now = func() time.Time { return now }

	err := service.ResetPassword(context.Background(), ports.ResetPasswordInput{
		Token:       "reset-token",
		NewPassword: "new-password",
	})
	if err != nil {
		t.Fatalf("ResetPassword returned error: %v", err)
	}
	if completedResetID != "reset-id" || completedCredentials.UserID != "user-id" || completedCredentials.PasswordHash != "new-hash" || !completedCredentials.UpdatedAt.Equal(now) || !completedUsedAt.Equal(now) {
		t.Fatalf("ResetPassword completed unexpected state: reset=%q credentials=%#v usedAt=%s", completedResetID, completedCredentials, completedUsedAt)
	}
}
