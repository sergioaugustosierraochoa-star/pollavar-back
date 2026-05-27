package config

import (
	"os"
	"time"
)

type Config struct {
	AppEnv            string
	APIAddr           string
	DatabaseURL       string
	ReadHeaderTimeout time.Duration
}

func Load() Config {
	return Config{
		AppEnv:            env("APP_ENV", "development"),
		APIAddr:           env("API_ADDR", ":8080"),
		DatabaseURL:       env("DATABASE_URL", ""),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
