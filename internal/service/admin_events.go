package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"tolqyn/backend/internal/apperr"
	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

// AdminEvents lists every event (any author, any status), latest start first.
func (s *Service) AdminEvents(ctx context.Context, status *string, cityID, categoryID *uuid.UUID, keyword string, page web.PageParams) (web.Page[model.EventSummaryResponse], error) {
	filter := store.EventFilter{PublicationStatus: status, CityID: cityID, CategoryID: categoryID, Keyword: keyword}
	events, total, err := s.store.EventsPage(ctx, filter, "e.start_at", true, page.Size, page.Page*page.Size)
	if err != nil {
		return web.Page[model.EventSummaryResponse]{}, err
	}
	return web.NewPage(model.Summaries(events), page, total), nil
}

// EventCounts is what the admin sidebar shows next to cities and categories.
type EventCounts struct {
	Total      int64            `json:"total"`
	Cities     map[string]int64 `json:"cities"`
	Categories map[string]int64 `json:"categories"`
}

func (s *Service) AdminEventCounts(ctx context.Context, cityID *uuid.UUID) (*EventCounts, error) {
	cities, categories, total, err := s.store.EventCounts(ctx, cityID)
	if err != nil {
		return nil, err
	}
	return &EventCounts{Total: total, Cities: cities, Categories: categories}, nil
}

// PublishEvent puts an event into the feed right away, whatever its status.
func (s *Service) PublishEvent(ctx context.Context, adminID, id uuid.UUID) (*model.EventResponse, error) {
	resp, err := s.changeStatus(ctx, id, func(tx *store.Store, e *model.Event) error {
		if e.PublicationStatus == model.PubPublished {
			return apperr.BadRequest("Мероприятие уже опубликовано")
		}
		now := s.now()
		e.PublicationStatus = model.PubPublished
		e.PublishedAt = &now
		e.RejectionReason = nil
		return tx.InsertModeration(ctx, e.ID, adminID, "PUBLISH", nil, now)
	})
	if err == nil {
		slog.Info("event published by admin", "id", id, "admin", adminID)
	}
	return resp, err
}

// UnpublishEvent takes an event out of the feed (ARCHIVED); it can be published again.
func (s *Service) UnpublishEvent(ctx context.Context, adminID, id uuid.UUID) (*model.EventResponse, error) {
	resp, err := s.changeStatus(ctx, id, func(tx *store.Store, e *model.Event) error {
		if e.PublicationStatus != model.PubPublished {
			return apperr.BadRequest("Снять можно только опубликованное мероприятие")
		}
		e.PublicationStatus = model.PubArchived
		return tx.InsertModeration(ctx, e.ID, adminID, "UNPUBLISH", nil, s.now())
	})
	if err == nil {
		slog.Info("event unpublished by admin", "id", id, "admin", adminID)
	}
	return resp, err
}

// DeleteEvent removes an event for good.
func (s *Service) DeleteEvent(ctx context.Context, adminID, id uuid.UUID) error {
	deleted, err := s.store.DeleteEvent(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return apperr.NotFound("Мероприятие", "id", id)
	}
	slog.Info("event deleted by admin", "id", id, "admin", adminID)
	return nil
}
