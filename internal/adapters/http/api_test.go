package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
	"pollavar-back/internal/platform/config"
)

type authUseCaseStub struct {
	register func(context.Context, ports.RegisterUserInput) (ports.AuthResult, error)
	login    func(context.Context, ports.LoginInput) (ports.AuthResult, error)
	profile  func(context.Context, string) (domain.User, error)
}

func (s authUseCaseStub) Register(ctx context.Context, input ports.RegisterUserInput) (ports.AuthResult, error) {
	if s.register == nil {
		return ports.AuthResult{}, errors.New("unexpected register")
	}
	return s.register(ctx, input)
}

func (s authUseCaseStub) Login(ctx context.Context, input ports.LoginInput) (ports.AuthResult, error) {
	if s.login == nil {
		return ports.AuthResult{}, errors.New("unexpected login")
	}
	return s.login(ctx, input)
}

func (s authUseCaseStub) Profile(ctx context.Context, token string) (domain.User, error) {
	if s.profile == nil {
		return domain.User{}, errors.New("unexpected profile")
	}
	return s.profile(ctx, token)
}

type tournamentUseCaseStub struct {
	list func(context.Context) ([]domain.Tournament, error)
	get  func(context.Context, string) (domain.Tournament, error)
}

func (s tournamentUseCaseStub) ListTournaments(ctx context.Context) ([]domain.Tournament, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list")
	}
	return s.list(ctx)
}

func (s tournamentUseCaseStub) GetTournament(ctx context.Context, slug string) (domain.Tournament, error) {
	if s.get == nil {
		return domain.Tournament{}, errors.New("unexpected get")
	}
	return s.get(ctx, slug)
}

func TestAPISuccessRoutes(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var registerInput ports.RegisterUserInput
	var loginInput ports.LoginInput
	var profileToken string

	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		register: func(_ context.Context, input ports.RegisterUserInput) (ports.AuthResult, error) {
			registerInput = input
			return authResult(now), nil
		},
		login: func(_ context.Context, input ports.LoginInput) (ports.AuthResult, error) {
			loginInput = input
			return authResult(now), nil
		},
		profile: func(_ context.Context, token string) (domain.User, error) {
			profileToken = token
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return []domain.Tournament{testTournament(now)}, nil
		},
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug != "fifa-world-cup-2026" {
				t.Fatalf("unexpected slug: %s", slug)
			}
			return testTournament(now), nil
		},
	})

	assertPing(t, handler)
	assertStatus(t, handler, http.MethodGet, "/api/v1/status", "", nil, http.StatusOK)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", `{"name":"Admin","username":"admin","email":"admin@example.com","password":"supersecret"}`, nil, http.StatusCreated)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", `{"identifier":"admin@example.com","password":"supersecret"}`, nil, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/auth/me", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments", "", nil, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/fifa-world-cup-2026", "", nil, http.StatusOK)

	if registerInput.Username != "admin" || registerInput.Email != "admin@example.com" {
		t.Fatalf("register input not forwarded: %#v", registerInput)
	}
	if loginInput.Identifier != "admin@example.com" || loginInput.Password != "supersecret" {
		t.Fatalf("login input not forwarded: %#v", loginInput)
	}
	if profileToken != "token" {
		t.Fatalf("profile token = %q, want token", profileToken)
	}
}

func TestAPIErrorRoutes(t *testing.T) {
	handler := NewAPI(config.Config{}, authUseCaseStub{
		register: func(context.Context, ports.RegisterUserInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidInput
		},
		login: func(context.Context, ports.LoginInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidCredentials
		},
		profile: func(context.Context, string) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
	}, tournamentUseCaseStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return nil, errors.New("list failed")
		},
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug == "missing" {
				return domain.Tournament{}, domain.ErrTournamentNotFound
			}
			return domain.Tournament{}, errors.New("get failed")
		},
	})

	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", `{"name":"Admin"}`, nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", `{"identifier":"admin"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/auth/me", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments", "", nil, http.StatusInternalServerError)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/missing", "", nil, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/broken", "", nil, http.StatusInternalServerError)
}

func TestWriteAuthError(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{err: domain.ErrUserAlreadyExists, status: http.StatusConflict, code: "user_already_exists"},
		{err: errors.New("other"), status: http.StatusInternalServerError, code: "internal_error"},
	}

	for _, tt := range tests {
		recorder := httptest.NewRecorder()
		writeAuthError(recorder, tt.err)
		if recorder.Code != tt.status {
			t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
		}
		assertErrorCode(t, recorder.Body.String(), tt.code)
	}
}

func TestRecovererHandlesPanic(t *testing.T) {
	handler := recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	assertErrorCode(t, recorder.Body.String(), "internal_error")
}

func assertPing(t *testing.T, handler http.Handler) {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /ping status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if recorder.Body.String() != "pong" {
		t.Fatalf("GET /ping body = %q, want %q", recorder.Body.String(), "pong")
	}
	if recorder.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatalf("GET /ping content-type = %q", recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("GET /ping missing nosniff header")
	}
}

func assertStatus(t *testing.T, handler http.Handler, method string, path string, body string, headers map[string]string, status int) {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("%s %s status = %d, want %d, body=%s", method, path, recorder.Code, status, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s content-type = %q", method, path, recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%s %s missing nosniff header", method, path)
	}
}

func assertErrorCode(t *testing.T, body string, code string) {
	t.Helper()

	var payload errorResponse
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("invalid error json: %v", err)
	}
	if payload.Code != code {
		t.Fatalf("code = %q, want %q", payload.Code, code)
	}
}

func authResult(now time.Time) ports.AuthResult {
	return ports.AuthResult{
		User:      testUser(now),
		Token:     "token",
		ExpiresAt: now.Add(time.Hour),
	}
}

func testUser(now time.Time) domain.User {
	return domain.User{
		ID:        "user-id",
		Name:      "Admin",
		Username:  "admin",
		Email:     "admin@example.com",
		Role:      domain.UserRoleParticipant,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func testTournament(now time.Time) domain.Tournament {
	return domain.Tournament{
		ID:         "fifa-world-cup-2026",
		Name:       "FIFA World Cup 2026",
		Slug:       "fifa-world-cup-2026",
		Sport:      "football",
		FormatCode: "groups",
		StartsAt:   now,
		EndsAt:     now.Add(24 * time.Hour),
		Groups: []domain.Group{
			{
				ID:   "group-a",
				Name: "A",
				Teams: []domain.Team{
					{ID: "MEX", Name: "Mexico", ShortName: "MEX", CountryCode: "MEX"},
					{ID: "COL", Name: "Colombia", ShortName: "COL", CountryCode: "COL"},
				},
			},
		},
	}
}
