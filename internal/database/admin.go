package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tolqyn/backend/internal/security"
)

// SeedAdminEmail is the administrator created by the initial migration with a demo password.
const SeedAdminEmail = "admin@eventhub.kz"

// SetSeedAdminPassword makes the seeded administrator's password equal to password.
// When it changes, the admin's refresh tokens are revoked so old sessions end.
// Does nothing if the account does not exist (e.g. it was deleted) or already has this password.
func SetSeedAdminPassword(ctx context.Context, pool *pgxpool.Pool, password string) error {
	var hash string
	err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE email = $1`, SeedAdminEmail).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Warn("ADMIN_PASSWORD is set, but the seed admin account does not exist", "email", SeedAdminEmail)
		return nil
	}
	if err != nil {
		return fmt.Errorf("read seed admin: %w", err)
	}
	if security.CheckPassword(hash, password) {
		return nil
	}
	newHash, err := security.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = now() WHERE email = $2`, newHash, SeedAdminEmail); err != nil {
		return fmt.Errorf("update admin password: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM refresh_tokens WHERE user_id = (SELECT id FROM users WHERE email = $1)`, SeedAdminEmail); err != nil {
		return fmt.Errorf("revoke admin sessions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	slog.Info("seed admin password set from ADMIN_PASSWORD", "email", SeedAdminEmail)
	return nil
}
