package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tolqyn/backend/internal/model"
)

const userSelect = `
SELECT u.id, u.email, u.password_hash, u.full_name, u.preferred_language, u.status, u.created_at, u.updated_at,
       c.id, c.name, c.code,
       COALESCE((SELECT array_agg(r.role ORDER BY r.role) FROM user_roles r WHERE r.user_id = u.id), '{}')
  FROM users u
  LEFT JOIN cities c ON c.id = u.city_id`

func scanUser(row pgx.Row) (*model.User, error) {
	var (
		u        model.User
		cityID   *uuid.UUID
		cityName *string
		cityCode *string
	)
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.PreferredLanguage, &u.Status,
		&u.CreatedAt, &u.UpdatedAt, &cityID, &cityName, &cityCode, &u.Roles)
	if err != nil {
		return nil, notFound(err)
	}
	if cityID != nil {
		u.City = &model.City{ID: *cityID, Name: *cityName, Code: *cityCode}
	}
	return &u, nil
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	return scanUser(s.db.QueryRow(ctx, userSelect+` WHERE u.id = $1`, id))
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*model.User, error) {
	return scanUser(s.db.QueryRow(ctx, userSelect+` WHERE u.email = $1`, email))
}

func (s *Store) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}

func (s *Store) InsertUser(ctx context.Context, u *model.User) error {
	var cityID *uuid.UUID
	if u.City != nil {
		cityID = &u.City.ID
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, full_name, city_id, preferred_language, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		u.ID, u.Email, u.PasswordHash, u.FullName, cityID, u.PreferredLanguage, u.Status, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return err
	}
	for _, role := range u.Roles {
		if err := s.AddRole(ctx, u.ID, role); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) AddRole(ctx context.Context, userID uuid.UUID, role string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, role)
	return err
}

// SaveUser writes the editable columns and the status of an existing user.
func (s *Store) SaveUser(ctx context.Context, u *model.User) error {
	var cityID *uuid.UUID
	if u.City != nil {
		cityID = &u.City.ID
	}
	_, err := s.db.Exec(ctx, `
		UPDATE users SET email = $2, password_hash = $3, full_name = $4, city_id = $5,
		                 preferred_language = $6, status = $7, updated_at = $8
		 WHERE id = $1`,
		u.ID, u.Email, u.PasswordHash, u.FullName, cityID, u.PreferredLanguage, u.Status, u.UpdatedAt)
	return err
}

func (s *Store) DeleteRoles(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID)
	return err
}

func (s *Store) DeleteMemberships(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM organization_members WHERE user_id = $1`, userID)
	return err
}

// --- refresh tokens ---

func (s *Store) DeleteRefreshTokensOfUser(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}

func (s *Store) InsertRefreshToken(ctx context.Context, t *model.RefreshToken) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, token, expires_at, revoked, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, t.ID, t.UserID, t.Token, t.ExpiresAt, t.Revoked, time.Now())
	return err
}

func (s *Store) RefreshTokenByValue(ctx context.Context, token string) (*model.RefreshToken, error) {
	var t model.RefreshToken
	err := s.db.QueryRow(ctx, `SELECT id, user_id, token, expires_at, revoked FROM refresh_tokens WHERE token = $1`, token).
		Scan(&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.Revoked)
	if err != nil {
		return nil, notFound(err)
	}
	return &t, nil
}

func (s *Store) RotateRefreshToken(ctx context.Context, id uuid.UUID, token string, expiresAt time.Time) error {
	_, err := s.db.Exec(ctx, `UPDATE refresh_tokens SET token = $2, expires_at = $3 WHERE id = $1`, id, token, expiresAt)
	return err
}

func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `UPDATE refresh_tokens SET revoked = TRUE WHERE token = $1`, token)
	return err
}

func (s *Store) DeleteRefreshToken(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE id = $1`, id)
	return err
}
