package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tolqyn/backend/internal/model"
)

func (s *Store) Cities(ctx context.Context) ([]model.City, error) {
	rows, err := s.db.Query(ctx, `SELECT id, name, code FROM cities ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.City, error) {
		var c model.City
		return c, r.Scan(&c.ID, &c.Name, &c.Code)
	})
}

func (s *Store) CityByID(ctx context.Context, id uuid.UUID) (*model.City, error) {
	var c model.City
	if err := s.db.QueryRow(ctx, `SELECT id, name, code FROM cities WHERE id = $1`, id).Scan(&c.ID, &c.Name, &c.Code); err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

func (s *Store) Categories(ctx context.Context) ([]model.Category, error) {
	rows, err := s.db.Query(ctx, `SELECT id, name, code, description FROM categories ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.Category, error) {
		var c model.Category
		return c, r.Scan(&c.ID, &c.Name, &c.Code, &c.Description)
	})
}

func (s *Store) Tags(ctx context.Context) ([]model.Tag, error) {
	rows, err := s.db.Query(ctx, `SELECT id, name FROM tags ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.Tag, error) {
		var t model.Tag
		return t, r.Scan(&t.ID, &t.Name)
	})
}
