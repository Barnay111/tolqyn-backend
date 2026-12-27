package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"tolqyn/backend/internal/apperr"
	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

type PerformerInput struct {
	Name        *string `json:"name"`
	Role        *string `json:"role"`
	Description *string `json:"description"`
	ImageURL    *string `json:"imageUrl"`
}

// EventRequest is the body of POST and PATCH /organizer/events. Absent (null) fields are
// left unchanged by PATCH; an empty list clears categories, tags, audiences or performers.
type EventRequest struct {
	Title                *string          `json:"title"`
	Description          *string          `json:"description"`
	StartAt              *time.Time       `json:"startAt"`
	EndAt                *time.Time       `json:"endAt"`
	RegistrationDeadline *time.Time       `json:"registrationDeadline"`
	CityID               *uuid.UUID       `json:"cityId"`
	OrganizationID       *uuid.UUID       `json:"organizationId"`
	Location             *string          `json:"location"`
	Format               *string          `json:"format"`
	Price                *model.Decimal   `json:"price"`
	Currency             *string          `json:"currency"`
	IsFree               *bool            `json:"isFree"`
	HasCertificate       *bool            `json:"hasCertificate"`
	HasPrizes            *bool            `json:"hasPrizes"`
	SourceURL            *string          `json:"sourceUrl"`
	ImageURL             *string          `json:"imageUrl"` // poster; "" removes it
	CategoryIDs          []uuid.UUID      `json:"categoryIds"`
	TagIDs               []uuid.UUID      `json:"tagIds"`
	TargetAudiences      []string         `json:"targetAudiences"`
	Performers           []PerformerInput `json:"performers"`
}

const maxPerformers = 30

func (r *EventRequest) validateCommon(v *web.Validator) {
	v.MaxLen("title", r.Title, 250, "validation.event.title.size")
	v.MaxLen("location", r.Location, 500, "validation.event.location.size")
	v.LenBetween("currency", r.Currency, 3, 10, "validation.event.currency.size")
	v.MaxLen("sourceUrl", r.SourceURL, 1000, "validation.event.source_url.size")
	v.MaxLen("imageUrl", r.ImageURL, 1000, "validation.event.image_url.size")
	if r.ImageURL != nil && strings.TrimSpace(*r.ImageURL) != "" {
		v.Check(isHTTPURL(*r.ImageURL), "imageUrl", "validation.event.image_url.invalid", 0)
	}
	if r.Price != nil && *r.Price != "" {
		v.Check(r.Price.Sign() >= 0, "price", "validation.event.price.positive_or_zero", 0)
	}
	if r.Format != nil {
		v.Check(model.Contains(model.EventFormats, *r.Format), "format", "validation.event.format.required", 0)
	}
	for _, a := range r.TargetAudiences {
		v.Check(model.Contains(model.TargetAudiences, a), "targetAudiences", "Некорректная целевая аудитория: "+a, 0)
	}
	v.Check(len(r.Performers) <= maxPerformers, "performers", "validation.event.performers.size", maxPerformers)
	for i, p := range r.Performers {
		f := fmt.Sprintf("performers[%d].", i)
		v.NotBlank(f+"name", p.Name, "validation.performer.name.required")
		v.MaxLen(f+"name", p.Name, 200, "validation.performer.name.size")
		v.MaxLen(f+"role", p.Role, 100, "validation.performer.role.size")
		v.MaxLen(f+"description", p.Description, 5000, "validation.performer.description.size")
		v.MaxLen(f+"imageUrl", p.ImageURL, 1000, "validation.performer.image_url.size")
	}
}

// ValidateCreate applies the rules of the former CreateEventRequest.
func (r *EventRequest) ValidateCreate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("title", r.Title, "validation.event.title.required")
	v.NotBlank("description", r.Description, "validation.event.description.required")
	v.Check(r.StartAt != nil, "startAt", "validation.event.start_at.required", 0)
	v.Check(r.EndAt != nil, "endAt", "validation.event.end_at.required", 0)
	v.Check(r.CityID != nil, "cityId", "validation.event.city_id.required", 0)
	v.Check(r.Format != nil, "format", "validation.event.format.required", 0)
	r.validateCommon(v)
	return v.Err()
}

// ValidateUpdate applies the rules of the former UpdateEventRequest; a title or description,
// when sent, must not be blank.
func (r *EventRequest) ValidateUpdate(lang string) error {
	v := web.NewValidator(lang)
	if r.Title != nil {
		v.NotBlank("title", r.Title, "validation.event.title.required")
	}
	if r.Description != nil {
		v.NotBlank("description", r.Description, "validation.event.description.required")
	}
	r.validateCommon(v)
	return v.Err()
}

func toPerformers(in []PerformerInput) []model.Performer {
	out := make([]model.Performer, 0, len(in))
	for _, p := range in {
		out = append(out, model.Performer{
			Name: strings.TrimSpace(*p.Name), Role: blankToNil(p.Role),
			Description: blankToNil(p.Description), ImageURL: blankToNil(p.ImageURL),
		})
	}
	return out
}

func validateDates(startAt, endAt time.Time, deadline *time.Time) error {
	if startAt.After(endAt) {
		return apperr.BadRequest("Дата начала не может быть позже даты окончания")
	}
	if deadline != nil && deadline.After(startAt) {
		return apperr.BadRequest("Крайний срок регистрации не может быть позже даты начала мероприятия")
	}
	return nil
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return nil
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func uniqueStrings(list []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// FeedQuery is the public feed filter (GET /events).
type FeedQuery struct {
	Filter   store.EventFilter
	SortBy   string
	SortDesc bool
	Page     web.PageParams
}

func (s *Service) PublicFeed(ctx context.Context, q FeedQuery) (web.Page[model.EventSummaryResponse], error) {
	column, ok := store.SortColumns[q.SortBy]
	if !ok {
		return web.Page[model.EventSummaryResponse]{}, apperr.BadRequest("Некорректное поле сортировки: " + q.SortBy)
	}
	published := model.PubPublished
	q.Filter.PublicationStatus = &published
	events, total, err := s.store.EventsPage(ctx, q.Filter, column, q.SortDesc, q.Page.Size, q.Page.Page*q.Page.Size)
	if err != nil {
		return web.Page[model.EventSummaryResponse]{}, err
	}
	return web.NewPage(model.Summaries(events), q.Page, total), nil
}

// EventByID shows published events to everyone; drafts and events under review only to
// moderators, admins, their creator and members of their organization.
func (s *Service) EventByID(ctx context.Context, p *security.Principal, id uuid.UUID) (*model.EventResponse, error) {
	event, err := s.store.EventByID(ctx, id)
	if err != nil {
		return nil, notFoundAs(err, "Мероприятие", id)
	}
	if event.PublicationStatus != model.PubPublished {
		if p == nil {
			return nil, apperr.Unauthorized("Пользователь не авторизован")
		}
		allowed := p.HasAnyRole(model.RoleAdmin, model.RoleModerator) || event.CreatedByID == p.ID
		if !allowed {
			if allowed, err = s.isMember(ctx, orgIDOf(event), p.ID); err != nil {
				return nil, err
			}
		}
		if !allowed {
			return nil, apperr.Forbidden("У вас нет прав для просмотра неопубликованного мероприятия")
		}
	}
	resp := event.Response()
	return &resp, nil
}

func orgIDOf(e *model.Event) *uuid.UUID {
	if e.Organization == nil {
		return nil
	}
	return &e.Organization.ID
}

// CreateEvent saves a new event as a draft.
func (s *Service) CreateEvent(ctx context.Context, p *security.Principal, req EventRequest) (*model.EventResponse, error) {
	if err := validateDates(*req.StartAt, *req.EndAt, req.RegistrationDeadline); err != nil {
		return nil, err
	}
	var saved *model.Event
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		if _, err := tx.UserByID(ctx, p.ID); err != nil {
			return notFoundAs(err, "Пользователь", p.ID)
		}
		city, err := tx.CityByID(ctx, *req.CityID)
		if err != nil {
			return notFoundAs(err, "Город", *req.CityID)
		}
		var org *model.Organization
		if req.OrganizationID != nil {
			if org, err = tx.OrganizationByID(ctx, *req.OrganizationID); err != nil {
				return notFoundAs(err, "Организация", *req.OrganizationID)
			}
			isAdmin := p.HasRole(model.RoleAdmin)
			member, err := tx.IsMember(ctx, org.ID, p.ID)
			if err != nil {
				return err
			}
			if !member && !isAdmin {
				return apperr.Forbidden("Вы не являетесь участником указанной организации")
			}
			if org.VerificationStatus != model.OrgVerified && !isAdmin {
				return apperr.Forbidden("Организация ещё не прошла верификацию — публиковать мероприятия от её имени нельзя")
			}
		}

		isFree := (req.IsFree != nil && *req.IsFree) || req.Price == nil || *req.Price == "" || req.Price.Sign() <= 0
		price := model.Decimal("0")
		if !isFree {
			price = *req.Price
		}
		currency := "KZT"
		if req.Currency != nil {
			currency = *req.Currency
		}
		now := s.now()
		event := &model.Event{
			ID: uuid.New(), Title: strings.TrimSpace(*req.Title), Description: strings.TrimSpace(*req.Description),
			StartAt: *req.StartAt, EndAt: *req.EndAt, RegistrationDeadline: req.RegistrationDeadline,
			City: city, Organization: org, Location: trimPtr(req.Location), Format: *req.Format,
			Price: &price, Currency: &currency, IsFree: isFree,
			HasCertificate:    req.HasCertificate != nil && *req.HasCertificate,
			HasPrizes:         req.HasPrizes != nil && *req.HasPrizes,
			PublicationStatus: model.PubDraft, EventStatus: model.EventScheduled,
			SourceURL: trimPtr(req.SourceURL), ImageURL: blankToNil(req.ImageURL), CreatedByID: p.ID, CreatedAt: now, UpdatedAt: now,
			TargetAudiences: uniqueStrings(req.TargetAudiences), Performers: toPerformers(req.Performers),
		}
		categories, tags := uniqueIDs(req.CategoryIDs), uniqueIDs(req.TagIDs)
		if categories == nil {
			categories = []uuid.UUID{}
		}
		if tags == nil {
			tags = []uuid.UUID{}
		}
		if err := tx.SaveEvent(ctx, event, categories, tags); err != nil {
			return err
		}
		saved, err = tx.EventByID(ctx, event.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	slog.Info("event created as draft", "id", saved.ID, "by", p.ID)
	resp := saved.Response()
	return &resp, nil
}

// checkOwnership: admins, the creator and members of the event's organization may edit.
func (s *Service) checkOwnership(ctx context.Context, p *security.Principal, e *model.Event) error {
	if p.HasRole(model.RoleAdmin) || e.CreatedByID == p.ID {
		return nil
	}
	member, err := s.isMember(ctx, orgIDOf(e), p.ID)
	if err != nil {
		return err
	}
	if !member {
		return apperr.Forbidden("У вас нет прав на редактирование этого мероприятия")
	}
	return nil
}

func (s *Service) UpdateEvent(ctx context.Context, p *security.Principal, id uuid.UUID, req EventRequest) (*model.EventResponse, error) {
	var saved *model.Event
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		event, err := tx.EventByID(ctx, id)
		if err != nil {
			return notFoundAs(err, "Мероприятие", id)
		}
		if err := s.checkOwnership(ctx, p, event); err != nil {
			return err
		}
		if req.StartAt != nil {
			event.StartAt = *req.StartAt
		}
		if req.EndAt != nil {
			event.EndAt = *req.EndAt
		}
		if req.RegistrationDeadline != nil {
			event.RegistrationDeadline = req.RegistrationDeadline
		}
		if err := validateDates(event.StartAt, event.EndAt, event.RegistrationDeadline); err != nil {
			return err
		}
		if req.Title != nil {
			event.Title = strings.TrimSpace(*req.Title)
		}
		if req.Description != nil {
			event.Description = strings.TrimSpace(*req.Description)
		}
		if req.Location != nil {
			event.Location = trimPtr(req.Location)
		}
		if req.Format != nil {
			event.Format = *req.Format
		}
		if req.Currency != nil {
			event.Currency = req.Currency
		}
		if req.HasCertificate != nil {
			event.HasCertificate = *req.HasCertificate
		}
		if req.HasPrizes != nil {
			event.HasPrizes = *req.HasPrizes
		}
		if req.SourceURL != nil {
			event.SourceURL = trimPtr(req.SourceURL)
		}
		if req.ImageURL != nil {
			event.ImageURL = blankToNil(req.ImageURL)
		}
		if req.CityID != nil {
			if event.City, err = tx.CityByID(ctx, *req.CityID); err != nil {
				return notFoundAs(err, "Город", *req.CityID)
			}
		}
		hasPrice := req.Price != nil && *req.Price != ""
		if req.IsFree != nil || hasPrice {
			isFree := (req.IsFree != nil && *req.IsFree) || (hasPrice && req.Price.Sign() <= 0)
			event.IsFree = isFree
			if isFree {
				zero := model.Decimal("0")
				event.Price = &zero
			} else if hasPrice {
				event.Price = req.Price
			}
		}
		if req.TargetAudiences != nil {
			event.TargetAudiences = uniqueStrings(req.TargetAudiences)
		}
		if req.Performers != nil {
			event.Performers = toPerformers(req.Performers)
		}
		event.UpdatedAt = s.now()
		if err := tx.SaveEvent(ctx, event, uniqueIDs(req.CategoryIDs), uniqueIDs(req.TagIDs)); err != nil {
			return err
		}
		saved, err = tx.EventByID(ctx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	slog.Info("event updated", "id", id)
	resp := saved.Response()
	return &resp, nil
}

// SubmitEvent sends a draft or rejected event to moderation.
func (s *Service) SubmitEvent(ctx context.Context, p *security.Principal, id uuid.UUID) (*model.EventResponse, error) {
	return s.changeStatus(ctx, id, func(tx *store.Store, e *model.Event) error {
		if err := s.checkOwnership(ctx, p, e); err != nil {
			return err
		}
		if e.PublicationStatus != model.PubDraft && e.PublicationStatus != model.PubRejected {
			return apperr.BadRequest("Мероприятие можно отправить на модерацию только из статуса Черновик или Отклонено")
		}
		e.PublicationStatus = model.PubPendingReview
		return nil
	})
}

// changeStatus loads an event, lets mutate change it and saves it in one transaction.
func (s *Service) changeStatus(ctx context.Context, id uuid.UUID, mutate func(tx *store.Store, e *model.Event) error) (*model.EventResponse, error) {
	var saved *model.Event
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		event, err := tx.EventByID(ctx, id)
		if err != nil {
			return notFoundAs(err, "Мероприятие", id)
		}
		if err := mutate(tx, event); err != nil {
			return err
		}
		event.UpdatedAt = s.now()
		if err := tx.SaveEvent(ctx, event, nil, nil); err != nil {
			return err
		}
		saved, err = tx.EventByID(ctx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	resp := saved.Response()
	return &resp, nil
}

// MyEvents lists the events the user created; with organizationID, all events of that
// organization (the user must be a member, or an admin).
func (s *Service) MyEvents(ctx context.Context, p *security.Principal, organizationID *uuid.UUID) ([]model.EventSummaryResponse, error) {
	filter := store.EventFilter{CreatedBy: &p.ID}
	if organizationID != nil {
		exists, err := s.store.OrganizationExists(ctx, *organizationID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, apperr.NotFound("Организация", "id", *organizationID)
		}
		member, err := s.store.IsMember(ctx, *organizationID, p.ID)
		if err != nil {
			return nil, err
		}
		if !member && !p.HasRole(model.RoleAdmin) {
			return nil, apperr.Forbidden("Вы не являетесь участником указанной организации")
		}
		filter = store.EventFilter{OrganizationID: organizationID}
	}
	events, err := s.store.EventsList(ctx, filter, "e.start_at", true)
	if err != nil {
		return nil, err
	}
	return model.Summaries(events), nil
}

// --- moderation ---

func (s *Service) PendingEvents(ctx context.Context, page web.PageParams) (web.Page[model.EventSummaryResponse], error) {
	pending := model.PubPendingReview
	events, total, err := s.store.EventsPage(ctx, store.EventFilter{PublicationStatus: &pending}, "e.created_at", false,
		page.Size, page.Page*page.Size)
	if err != nil {
		return web.Page[model.EventSummaryResponse]{}, err
	}
	return web.NewPage(model.Summaries(events), page, total), nil
}

func (s *Service) moderate(ctx context.Context, moderatorID, id uuid.UUID, action string, reason *string) (*model.EventResponse, error) {
	resp, err := s.changeStatus(ctx, id, func(tx *store.Store, e *model.Event) error {
		if e.PublicationStatus != model.PubPendingReview {
			return apperr.BadRequest("Мероприятие не находится на модерации")
		}
		if _, err := tx.UserByID(ctx, moderatorID); err != nil {
			return notFoundAs(err, "Модератор", moderatorID)
		}
		now := s.now()
		if action == "APPROVE" {
			e.PublicationStatus = model.PubPublished
			e.PublishedAt = &now
			e.RejectionReason = nil
		} else {
			e.PublicationStatus = model.PubRejected
			e.RejectionReason = reason
		}
		return tx.InsertModeration(ctx, e.ID, moderatorID, action, reason, now)
	})
	if err == nil {
		slog.Info("event moderated", "id", id, "action", action, "moderator", moderatorID)
	}
	return resp, err
}

func (s *Service) ApproveEvent(ctx context.Context, moderatorID, id uuid.UUID) (*model.EventResponse, error) {
	return s.moderate(ctx, moderatorID, id, "APPROVE", nil)
}

type RejectEventRequest struct {
	Reason *string `json:"reason"`
}

func (r *RejectEventRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("reason", r.Reason, "Причина отклонения обязательна")
	return v.Err()
}

func (s *Service) RejectEvent(ctx context.Context, moderatorID, id uuid.UUID, reason string) (*model.EventResponse, error) {
	return s.moderate(ctx, moderatorID, id, "REJECT", &reason)
}

// --- favorites ---

func (s *Service) AddFavorite(ctx context.Context, userID, eventID uuid.UUID) error {
	exists, err := s.store.FavoriteExists(ctx, userID, eventID)
	if err != nil {
		return err
	}
	if exists {
		return apperr.Conflict("Мероприятие уже добавлено в избранное")
	}
	event, err := s.store.EventByID(ctx, eventID)
	if err != nil {
		return notFoundAs(err, "Мероприятие", eventID)
	}
	if event.PublicationStatus != model.PubPublished {
		return apperr.NotFoundMsg("Мероприятие недоступно для добавления в избранное")
	}
	if err := s.store.InsertFavorite(ctx, userID, eventID, s.now()); err != nil {
		if store.IsUniqueViolation(err) {
			return apperr.Conflict("Мероприятие уже добавлено в избранное")
		}
		return err
	}
	return nil
}

func (s *Service) RemoveFavorite(ctx context.Context, userID, eventID uuid.UUID) error {
	removed, err := s.store.DeleteFavorite(ctx, userID, eventID)
	if err != nil {
		return err
	}
	if !removed {
		return apperr.NotFoundMsg("Мероприятие не найдено в избранном")
	}
	return nil
}

func (s *Service) Favorites(ctx context.Context, userID uuid.UUID, page web.PageParams) (web.Page[model.EventSummaryResponse], error) {
	events, total, err := s.store.FavoriteEventsPage(ctx, userID, page.Size, page.Page*page.Size)
	if err != nil {
		return web.Page[model.EventSummaryResponse]{}, err
	}
	return web.NewPage(model.Summaries(events), page, total), nil
}

// isHTTPURL reports whether s is an absolute http(s) link: posters are shown by URL in the
// app and on the site, so anything else would only show a broken picture.
func isHTTPURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}
