package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv                       string
	APIAddr                      string
	DatabaseURL                  string
	EmailProvider                string
	AppPublicURL                 string
	PasswordResetTokenTTLMinutes int
	ReadHeaderTimeout            time.Duration
}

func Load() Config {
	return Config{
		AppEnv:                       env("APP_ENV", "development"),
		APIAddr:                      env("API_ADDR", ":8080"),
		DatabaseURL:                  env("DATABASE_URL", ""),
		EmailProvider:                env("EMAIL_PROVIDER", "log"),
		AppPublicURL:                 env("APP_PUBLIC_URL", "http://localhost:3001"),
		PasswordResetTokenTTLMinutes: envInt("PASSWORD_RESET_TOKEN_TTL_MINUTES", 30),
		ReadHeaderTimeout:            5 * time.Second,
	}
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
