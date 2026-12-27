package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tolqyn/backend/internal/model"
)

const eventSelect = `
SELECT e.id, e.title, e.description, e.start_at, e.end_at, e.registration_deadline,
       c.id, c.name, c.code,
       o.id, o.name, o.description, o.contacts, o.verification_status, o.created_by, o.created_at,
       e.location, e.event_format, e.price::text, e.currency, e.is_free, e.has_certificate, e.has_prizes,
       e.publication_status, e.event_status, e.source_url, e.image_url, e.rejection_reason,
       e.created_by, e.created_at, e.updated_at, e.published_at
  FROM events e
  JOIN cities c ON c.id = e.city_id
  LEFT JOIN organizations o ON o.id = e.organization_id`

func scanEvent(row pgx.Row) (*model.Event, error) {
	var (
		e        model.Event
		city     model.City
		orgID    *uuid.UUID
		orgName  *string
		orgDesc  *string
		orgCont  *string
		orgStat  *string
		orgBy    *uuid.UUID
		orgAt    *time.Time
		priceTxt *string
	)
	err := row.Scan(&e.ID, &e.Title, &e.Description, &e.StartAt, &e.EndAt, &e.RegistrationDeadline,
		&city.ID, &city.Name, &city.Code,
		&orgID, &orgName, &orgDesc, &orgCont, &orgStat, &orgBy, &orgAt,
		&e.Location, &e.Format, &priceTxt, &e.Currency, &e.IsFree, &e.HasCertificate, &e.HasPrizes,
		&e.PublicationStatus, &e.EventStatus, &e.SourceURL, &e.ImageURL, &e.RejectionReason,
		&e.CreatedByID, &e.CreatedAt, &e.UpdatedAt, &e.PublishedAt)
	if err != nil {
		return nil, err
	}
	e.City = &city
	if orgID != nil {
		e.Organization = &model.Organization{
			ID: *orgID, Name: *orgName, Description: orgDesc, Contacts: orgCont,
			VerificationStatus: *orgStat, CreatedByID: *orgBy, CreatedAt: *orgAt,
		}
	}
	if priceTxt != nil {
		d := model.Decimal(*priceTxt)
		e.Price = &d
	}
	return &e, nil
}

// EventByID loads one event with all its relations.
func (s *Store) EventByID(ctx context.Context, id uuid.UUID) (*model.Event, error) {
	e, err := scanEvent(s.db.QueryRow(ctx, eventSelect+` WHERE e.id = $1`, id))
	if err != nil {
		return nil, notFound(err)
	}
	if err := s.loadRelations(ctx, []*model.Event{e}); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Store) queryEvents(ctx context.Context, sql string, args ...any) ([]*model.Event, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	events, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*model.Event, error) { return scanEvent(r) })
	if err != nil {
		return nil, err
	}
	return events, s.loadRelations(ctx, events)
}

// loadRelations fills categories, tags, audiences and performers with one query each.
func (s *Store) loadRelations(ctx context.Context, events []*model.Event) error {
	if len(events) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(events))
	byID := make(map[uuid.UUID]*model.Event, len(events))
	for i, e := range events {
		ids[i] = e.ID
		byID[e.ID] = e
	}

	rows, err := s.db.Query(ctx, `
		SELECT ec.event_id, c.id, c.name, c.code, c.description
		  FROM event_categories ec JOIN categories c ON c.id = ec.category_id
		 WHERE ec.event_id = ANY($1) ORDER BY c.name`, ids)
	if err != nil {
		return err
	}
	var eventID uuid.UUID
	var cat model.Category
	if _, err := pgx.ForEachRow(rows, []any{&eventID, &cat.ID, &cat.Name, &cat.Code, &cat.Description}, func() error {
		byID[eventID].Categories = append(byID[eventID].Categories, cat)
		return nil
	}); err != nil {
		return err
	}

	rows, err = s.db.Query(ctx, `
		SELECT et.event_id, t.id, t.name
		  FROM event_tags et JOIN tags t ON t.id = et.tag_id
		 WHERE et.event_id = ANY($1) ORDER BY t.name`, ids)
	if err != nil {
		return err
	}
	var tag model.Tag
	if _, err := pgx.ForEachRow(rows, []any{&eventID, &tag.ID, &tag.Name}, func() error {
		byID[eventID].Tags = append(byID[eventID].Tags, tag)
		return nil
	}); err != nil {
		return err
	}

	rows, err = s.db.Query(ctx, `SELECT event_id, audience FROM event_audiences WHERE event_id = ANY($1) ORDER BY audience`, ids)
	if err != nil {
		return err
	}
	var audience string
	if _, err := pgx.ForEachRow(rows, []any{&eventID, &audience}, func() error {
		byID[eventID].TargetAudiences = append(byID[eventID].TargetAudiences, audience)
		return nil
	}); err != nil {
		return err
	}

	rows, err = s.db.Query(ctx, `
		SELECT event_id, name, role, description, image_url
		  FROM event_performers WHERE event_id = ANY($1) ORDER BY event_id, position`, ids)
	if err != nil {
		return err
	}
	var p model.Performer
	_, err = pgx.ForEachRow(rows, []any{&eventID, &p.Name, &p.Role, &p.Description, &p.ImageURL}, func() error {
		byID[eventID].Performers = append(byID[eventID].Performers, p)
		p = model.Performer{}
		return nil
	})
	return err
}

// EventFilter narrows event lists; nil / false fields are ignored.
type EventFilter struct {
	PublicationStatus    *string
	CityID               *uuid.UUID
	CityCode             *string // cities.code, e.g. "almaty"
	CategoryID           *uuid.UUID
	OrganizationID       *uuid.UUID
	CreatedBy            *uuid.UUID
	Format               *string
	Audience             *string
	FreeOnly             bool
	HasCertificate       bool
	HasPrizes            bool
	Keyword              string
	StartFrom, StartTo   *time.Time
	ActiveFrom, ActiveTo *time.Time // interval overlap: end_at > ActiveFrom AND start_at < ActiveTo
	OpenRegistrationOnly bool
}

func (f EventFilter) where() (string, []any) {
	var conds []string
	var args []any
	add := func(cond string, arg any) {
		args = append(args, arg)
		conds = append(conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.PublicationStatus != nil {
		add("e.publication_status = ?", *f.PublicationStatus)
	}
	if f.OrganizationID != nil {
		add("e.organization_id = ?", *f.OrganizationID)
	}
	if f.CreatedBy != nil {
		add("e.created_by = ?", *f.CreatedBy)
	}
	if f.CityID != nil {
		add("e.city_id = ?", *f.CityID)
	}
	if f.CityCode != nil {
		add("e.city_id = (SELECT id FROM cities WHERE code = ?)", *f.CityCode)
	}
	if f.CategoryID != nil {
		add("EXISTS (SELECT 1 FROM event_categories x WHERE x.event_id = e.id AND x.category_id = ?)", *f.CategoryID)
	}
	if f.Format != nil {
		add("e.event_format = ?", *f.Format)
	}
	if f.FreeOnly {
		conds = append(conds, "e.is_free")
	}
	if f.HasCertificate {
		conds = append(conds, "e.has_certificate")
	}
	if f.HasPrizes {
		conds = append(conds, "e.has_prizes")
	}
	if f.Audience != nil {
		add("EXISTS (SELECT 1 FROM event_audiences x WHERE x.event_id = e.id AND x.audience = ?)", *f.Audience)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		args = append(args, "%"+strings.ToLower(kw)+"%")
		conds = append(conds, fmt.Sprintf("(lower(e.title) LIKE $%d OR lower(e.description) LIKE $%d)", len(args), len(args)))
	}
	if f.StartFrom != nil {
		add("e.start_at >= ?", *f.StartFrom)
	}
	if f.StartTo != nil {
		add("e.start_at <= ?", *f.StartTo)
	}
	if f.ActiveFrom != nil {
		add("e.end_at > ?", *f.ActiveFrom)
	}
	if f.ActiveTo != nil {
		add("e.start_at < ?", *f.ActiveTo)
	}
	if f.OpenRegistrationOnly {
		add("(e.registration_deadline IS NULL OR e.registration_deadline >= ?)", time.Now())
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// SortColumns maps API sort properties to columns.
var SortColumns = map[string]string{
	"startAt":              "e.start_at",
	"endAt":                "e.end_at",
	"createdAt":            "e.created_at",
	"updatedAt":            "e.updated_at",
	"publishedAt":          "e.published_at",
	"registrationDeadline": "e.registration_deadline",
	"title":                "e.title",
	"price":                "e.price",
}

func orderBy(column string, desc bool) string {
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	return fmt.Sprintf(" ORDER BY %s %s, e.id", column, dir)
}

// EventsPage returns one page of events matching f, sorted by column (a SortColumns value).
func (s *Store) EventsPage(ctx context.Context, f EventFilter, column string, desc bool, limit, offset int) ([]*model.Event, int64, error) {
	where, args := f.where()
	var total int64
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM events e`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	n := len(args)
	args = append(args, limit, offset)
	events, err := s.queryEvents(ctx, eventSelect+where+orderBy(column, desc)+fmt.Sprintf(" LIMIT $%d OFFSET $%d", n+1, n+2), args...)
	return events, total, err
}

// EventsList returns every event matching f.
func (s *Store) EventsList(ctx context.Context, f EventFilter, column string, desc bool) ([]*model.Event, error) {
	where, args := f.where()
	return s.queryEvents(ctx, eventSelect+where+orderBy(column, desc), args...)
}

// EventCounts: events per city, and per category within cityID (nil = all cities). Every status counts.
func (s *Store) EventCounts(ctx context.Context, cityID *uuid.UUID) (cities, categories map[string]int64, total int64, err error) {
	cities, categories = map[string]int64{}, map[string]int64{}
	scan := func(into map[string]int64, sql string, args ...any) error {
		rows, err := s.db.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var n int64
			if err := rows.Scan(&id, &n); err != nil {
				return err
			}
			into[id.String()] = n
		}
		return rows.Err()
	}
	if err = scan(cities, `SELECT city_id, count(*) FROM events WHERE city_id IS NOT NULL GROUP BY city_id`); err != nil {
		return
	}
	if err = scan(categories, `
		SELECT ec.category_id, count(*) FROM event_categories ec JOIN events e ON e.id = ec.event_id
		WHERE $1::uuid IS NULL OR e.city_id = $1 GROUP BY ec.category_id`, cityID); err != nil {
		return
	}
	err = s.db.QueryRow(ctx, `SELECT count(*) FROM events WHERE $1::uuid IS NULL OR city_id = $1`, cityID).Scan(&total)
	return
}

// DeleteEvent removes an event; categories, tags, favorites and history go with it (ON DELETE CASCADE).
func (s *Store) DeleteEvent(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// SaveEvent inserts or fully updates an event together with its relations.
func (s *Store) SaveEvent(ctx context.Context, e *model.Event, categoryIDs, tagIDs []uuid.UUID) error {
	var orgID *uuid.UUID
	if e.Organization != nil {
		orgID = &e.Organization.ID
	}
	var price *string
	if e.Price != nil {
		p := string(*e.Price)
		price = &p
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO events (id, organization_id, city_id, title, description, start_at, end_at, registration_deadline,
		                    location, event_format, price, currency, is_free, has_certificate, has_prizes,
		                    publication_status, event_status, source_url, rejection_reason, created_by,
		                    created_at, updated_at, published_at, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::numeric, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
		ON CONFLICT (id) DO UPDATE SET
		    organization_id = EXCLUDED.organization_id, city_id = EXCLUDED.city_id, title = EXCLUDED.title,
		    description = EXCLUDED.description, start_at = EXCLUDED.start_at, end_at = EXCLUDED.end_at,
		    registration_deadline = EXCLUDED.registration_deadline, location = EXCLUDED.location,
		    event_format = EXCLUDED.event_format, price = EXCLUDED.price, currency = EXCLUDED.currency,
		    is_free = EXCLUDED.is_free, has_certificate = EXCLUDED.has_certificate, has_prizes = EXCLUDED.has_prizes,
		    publication_status = EXCLUDED.publication_status, event_status = EXCLUDED.event_status,
		    source_url = EXCLUDED.source_url, rejection_reason = EXCLUDED.rejection_reason,
		    updated_at = EXCLUDED.updated_at, published_at = EXCLUDED.published_at, image_url = EXCLUDED.image_url`,
		e.ID, orgID, e.City.ID, e.Title, e.Description, e.StartAt, e.EndAt, e.RegistrationDeadline,
		e.Location, e.Format, price, e.Currency, e.IsFree, e.HasCertificate, e.HasPrizes,
		e.PublicationStatus, e.EventStatus, e.SourceURL, e.RejectionReason, e.CreatedByID,
		e.CreatedAt, e.UpdatedAt, e.PublishedAt, e.ImageURL)
	if err != nil {
		return err
	}
	if categoryIDs != nil {
		if err := s.replaceLinks(ctx, e.ID, "event_categories", "category_id", "categories", categoryIDs); err != nil {
			return err
		}
	}
	if tagIDs != nil {
		if err := s.replaceLinks(ctx, e.ID, "event_tags", "tag_id", "tags", tagIDs); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec(ctx, `DELETE FROM event_audiences WHERE event_id = $1`, e.ID); err != nil {
		return err
	}
	for _, a := range e.TargetAudiences {
		if _, err := s.db.Exec(ctx, `INSERT INTO event_audiences (event_id, audience) VALUES ($1, $2) ON CONFLICT DO NOTHING`, e.ID, a); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec(ctx, `DELETE FROM event_performers WHERE event_id = $1`, e.ID); err != nil {
		return err
	}
	for i, p := range e.Performers {
		if _, err := s.db.Exec(ctx, `
			INSERT INTO event_performers (event_id, position, name, role, description, image_url)
			VALUES ($1, $2, $3, $4, $5, $6)`, e.ID, i, p.Name, p.Role, p.Description, p.ImageURL); err != nil {
			return err
		}
	}
	return nil
}

// replaceLinks sets the event's links to the given ids; ids that do not exist are skipped,
// as the former findAllById did.
func (s *Store) replaceLinks(ctx context.Context, eventID uuid.UUID, table, column, target string, ids []uuid.UUID) error {
	if _, err := s.db.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE event_id = $1`, table), eventID); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := s.db.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (event_id, %s) SELECT $1, id FROM %s WHERE id = ANY($2)`, table, column, target),
		eventID, ids)
	return err
}

func (s *Store) InsertModeration(ctx context.Context, eventID, moderatorID uuid.UUID, action string, reason *string, now time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO moderation_history (id, event_id, moderator_id, action, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, uuid.New(), eventID, moderatorID, action, reason, now)
	return err
}
