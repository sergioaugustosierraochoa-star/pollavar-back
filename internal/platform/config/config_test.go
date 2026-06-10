package config

import (
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("API_ADDR", "")
	t.Setenv("DATABASE_URL", "")

	cfg := Load()
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q, want development", cfg.AppEnv)
	}
	if cfg.APIAddr != ":8080" {
		t.Fatalf("APIAddr = %q, want :8080", cfg.APIAddr)
	}
	if cfg.DatabaseURL != "" {
		t.Fatalf("DatabaseURL = %q, want empty", cfg.DatabaseURL)
	}
	if len(cfg.CORSAllowedOrigins) != 4 {
		t.Fatalf("CORSAllowedOrigins length = %d, want 4", len(cfg.CORSAllowedOrigins))
	}
	if cfg.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("ReadHeaderTimeout = %s, want 5s", cfg.ReadHeaderTimeout)
	}
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("API_ADDR", ":18080")
	t.Setenv("PORT", "19090")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://admin.example, https://participants.example")

	cfg := Load()
	if cfg.AppEnv != "test" {
		t.Fatalf("AppEnv = %q, want test", cfg.AppEnv)
	}
	if cfg.APIAddr != ":18080" {
		t.Fatalf("APIAddr = %q, want :18080", cfg.APIAddr)
	}
	if cfg.DatabaseURL != "postgres://example" {
		t.Fatalf("DatabaseURL = %q, want postgres://example", cfg.DatabaseURL)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "https://admin.example" || cfg.CORSAllowedOrigins[1] != "https://participants.example" {
		t.Fatalf("CORSAllowedOrigins = %#v", cfg.CORSAllowedOrigins)
	}
}

func TestLoadUsesPortWhenAPIAddrIsMissing(t *testing.T) {
	t.Setenv("API_ADDR", "")
	t.Setenv("PORT", "19090")

	cfg := Load()
	if cfg.APIAddr != ":19090" {
		t.Fatalf("APIAddr = %q, want :19090", cfg.APIAddr)
	}
}
