// Command server runs the Tolqyn API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"tolqyn/backend/internal/cache"
	"tolqyn/backend/internal/config"
	"tolqyn/backend/internal/database"
	"tolqyn/backend/internal/handler"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/service"
	"tolqyn/backend/internal/store"
)

func main() {
	level := slog.LevelInfo
	if strings.EqualFold(os.Getenv("LOG_LEVEL"), "debug") {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
	// All instants are stored and returned in UTC ("...Z"), as the Java backend did.
	time.Local = time.UTC

	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}
	if cfg.AdminPassword != "" {
		if err := database.SetSeedAdminPassword(ctx, pool, cfg.AdminPassword); err != nil {
			return err
		}
	}

	redisCache := cache.Connect(ctx, cfg.RedisAddr, cfg.RedisPassword)
	defer redisCache.Close()

	tokens, err := security.NewTokenProvider(cfg.JWTSecret, cfg.AccessTokenTTL)
	if err != nil {
		return err
	}
	svc := service.New(store.New(pool), redisCache, tokens, cfg.RefreshTokenTTL)

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return fmt.Errorf("upload dir: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Router(svc, handler.Uploads{Dir: cfg.UploadDir, PublicURL: cfg.PublicURL}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
