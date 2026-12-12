package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tolqyn/backend/internal/model"
)

const orgSelect = `SELECT o.id, o.name, o.description, o.contacts, o.verification_status, o.created_by, o.created_at FROM organizations o`

func scanOrg(row pgx.Row) (model.Organization, error) {
	var o model.Organization
	err := row.Scan(&o.ID, &o.Name, &o.Description, &o.Contacts, &o.VerificationStatus, &o.CreatedByID, &o.CreatedAt)
	return o, err
}

func (s *Store) collectOrgs(ctx context.Context, sql string, args ...any) ([]model.Organization, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.Organization, error) { return scanOrg(r) })
}

func (s *Store) OrganizationByID(ctx context.Context, id uuid.UUID) (*model.Organization, error) {
	o, err := scanOrg(s.db.QueryRow(ctx, orgSelect+` WHERE o.id = $1`, id))
	if err != nil {
		return nil, notFound(err)
	}
	return &o, nil
}

func (s *Store) OrganizationExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM organizations WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (s *Store) OrganizationsOfMember(ctx context.Context, userID uuid.UUID) ([]model.Organization, error) {
	return s.collectOrgs(ctx, orgSelect+`
		JOIN organization_members m ON m.organization_id = o.id
		WHERE m.user_id = $1 ORDER BY m.created_at, o.name`, userID)
}

func (s *Store) OrganizationsByStatus(ctx context.Context, status string) ([]model.Organization, error) {
	return s.collectOrgs(ctx, orgSelect+` WHERE o.verification_status = $1 ORDER BY o.created_at`, status)
}

func (s *Store) InsertOrganization(ctx context.Context, o *model.Organization, now time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO organizations (id, name, description, contacts, verification_status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`,
		o.ID, o.Name, o.Description, o.Contacts, o.VerificationStatus, o.CreatedByID, now)
	return err
}

func (s *Store) InsertMember(ctx context.Context, orgID, userID uuid.UUID, role string, now time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO organization_members (id, organization_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4, $5)`, uuid.New(), orgID, userID, role, now)
	return err
}

func (s *Store) SetVerificationStatus(ctx context.Context, orgID uuid.UUID, status string, now time.Time) error {
	_, err := s.db.Exec(ctx, `UPDATE organizations SET verification_status = $2, updated_at = $3 WHERE id = $1`, orgID, status, now)
	return err
}

func (s *Store) IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM organization_members WHERE organization_id = $1 AND user_id = $2)`,
		orgID, userID).Scan(&exists)
	return exists, err
}

func (s *Store) CountEvents(ctx context.Context, orgID uuid.UUID, publicationStatus string) (int64, error) {
	var n int64
	err := s.db.QueryRow(ctx, `SELECT count(*) FROM events WHERE organization_id = $1 AND publication_status = $2`,
		orgID, publicationStatus).Scan(&n)
	return n, err
}
