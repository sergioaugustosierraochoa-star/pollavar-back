package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv                       string
	APIAddr                      string
	DatabaseURL                  string
	EmailProvider                string
	AppPublicURL                 string
	PasswordResetTokenTTLMinutes int
	CORSAllowedOrigins           []string
	ReadHeaderTimeout            time.Duration
}

func Load() Config {
	return Config{
		AppEnv:                       env("APP_ENV", "development"),
		APIAddr:                      apiAddr(),
		DatabaseURL:                  env("DATABASE_URL", ""),
		EmailProvider:                env("EMAIL_PROVIDER", "log"),
		AppPublicURL:                 env("APP_PUBLIC_URL", "http://localhost:3001"),
		PasswordResetTokenTTLMinutes: envInt("PASSWORD_RESET_TOKEN_TTL_MINUTES", 30),
		CORSAllowedOrigins:           envCSV("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000,http://localhost:3001,http://127.0.0.1:3001"),
		ReadHeaderTimeout:            5 * time.Second,
	}
}

func apiAddr() string {
	if value := os.Getenv("API_ADDR"); value != "" {
		return value
	}
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envCSV(key string, fallback string) []string {
	value := env(key, fallback)
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
