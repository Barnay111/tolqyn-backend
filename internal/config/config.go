// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	RedisAddr       string // empty: caching disabled
	RedisPassword   string
	JWTSecret       string // base64, as in the former Spring config
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	// AdminPassword, when set, replaces the password of the seeded admin@eventhub.kz
	// at startup, so the demo password from the migration never works in production.
	AdminPassword string
	// UploadDir keeps uploaded event posters; PublicURL is the address they are linked from
	// (https://api.tolqynapp.kz). Empty PublicURL: taken from each request.
	UploadDir string
	PublicURL string
}

// Load reads the environment. Defaults match docker-compose and local development.
func Load() (Config, error) {
	cfg := Config{
		Port:          env("PORT", env("SERVER_PORT", "8080")),
		DatabaseURL:   env("DATABASE_URL", "postgres://postgres:postgrespassword@localhost:5432/events_hub_db?sslmode=disable"),
		RedisAddr:     env("REDIS_ADDR", "localhost:6379"),
		RedisPassword: env("REDIS_PASSWORD", ""),
		JWTSecret:     env("JWT_SECRET", "404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970"),
		AdminPassword: env("ADMIN_PASSWORD", ""),
		UploadDir:     env("UPLOAD_DIR", "uploads"),
		PublicURL:     env("PUBLIC_URL", ""),
	}
	if cfg.AdminPassword != "" && len(cfg.AdminPassword) < 12 {
		return cfg, fmt.Errorf("ADMIN_PASSWORD: use at least 12 characters")
	}
	var err error
	if cfg.AccessTokenTTL, err = envMillis("JWT_ACCESS_EXPIRATION_MS", 24*time.Hour); err != nil {
		return cfg, err
	}
	if cfg.RefreshTokenTTL, err = envMillis("JWT_REFRESH_EXPIRATION_MS", 7*24*time.Hour); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envMillis(key string, def time.Duration) (time.Duration, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def, nil
	}
	ms, err := strconv.ParseInt(v, 10, 64)
	if err != nil || ms <= 0 {
		return 0, fmt.Errorf("%s: expected a positive number of milliseconds, got %q", key, v)
	}
	return time.Duration(ms) * time.Millisecond, nil
}
