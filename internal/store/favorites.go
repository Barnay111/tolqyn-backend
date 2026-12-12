package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"tolqyn/backend/internal/model"
)

func (s *Store) FavoriteExists(ctx context.Context, userID, eventID uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM favorites WHERE user_id = $1 AND event_id = $2)`, userID, eventID).Scan(&exists)
	return exists, err
}

func (s *Store) InsertFavorite(ctx context.Context, userID, eventID uuid.UUID, now time.Time) error {
	_, err := s.db.Exec(ctx, `INSERT INTO favorites (id, user_id, event_id, created_at) VALUES ($1, $2, $3, $4)`,
		uuid.New(), userID, eventID, now)
	return err
}

// DeleteFavorite reports whether a row was removed.
func (s *Store) DeleteFavorite(ctx context.Context, userID, eventID uuid.UUID) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1 AND event_id = $2`, userID, eventID)
	return tag.RowsAffected() > 0, err
}

func (s *Store) DeleteFavoritesOfUser(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1`, userID)
	return err
}

// FavoriteEventsPage lists the user's favorite published events, most recently added first.
func (s *Store) FavoriteEventsPage(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*model.Event, int64, error) {
	const from = ` JOIN favorites f ON f.event_id = e.id AND f.user_id = $1 WHERE e.publication_status = $2`
	var total int64
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM events e`+from, userID, model.PubPublished).Scan(&total); err != nil {
		return nil, 0, err
	}
	events, err := s.queryEvents(ctx, eventSelect+from+" ORDER BY f.created_at DESC, e.id LIMIT $3 OFFSET $4",
		userID, model.PubPublished, limit, offset)
	return events, total, err
}
