package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

type CreateOrganizationRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Contacts    *string `json:"contacts"`
}

func (r *CreateOrganizationRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("name", r.Name, "Название организации обязательное")
	v.MaxLen("name", r.Name, 250, "Название не должно превышать 250 символов")
	v.NotBlank("description", r.Description, "Описание организации обязательное")
	return v.Err()
}

// CreateOrganization files an application; the applicant becomes its owner. A moderator
// verifies it later, which grants the organizer role.
func (s *Service) CreateOrganization(ctx context.Context, userID uuid.UUID, req CreateOrganizationRequest) (*model.Organization, error) {
	var org *model.Organization
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		if _, err := tx.UserByID(ctx, userID); err != nil {
			return notFoundAs(err, "Пользователь", userID)
		}
		now := s.now()
		org = &model.Organization{
			ID: uuid.New(), Name: strings.TrimSpace(*req.Name), Description: trimPtr(req.Description),
			Contacts: trimPtr(req.Contacts), VerificationStatus: model.OrgPending, CreatedByID: userID, CreatedAt: now,
		}
		if err := tx.InsertOrganization(ctx, org, now); err != nil {
			return err
		}
		return tx.InsertMember(ctx, org.ID, userID, model.MemberOwner, now)
	})
	if err != nil {
		return nil, err
	}
	slog.Info("organization application submitted", "id", org.ID, "by", userID)
	return org, nil
}

// OrganizationProfile is the public card; only verified organizations are visible, others
// answer 404 so their existence is not disclosed.
func (s *Service) OrganizationProfile(ctx context.Context, id uuid.UUID) (*model.OrganizationProfile, error) {
	org, err := s.store.OrganizationByID(ctx, id)
	if err == nil && org.VerificationStatus != model.OrgVerified {
		err = store.ErrNotFound
	}
	if err != nil {
		return nil, notFoundAs(err, "Организация", id)
	}
	count, err := s.store.CountEvents(ctx, id, model.PubPublished)
	if err != nil {
		return nil, err
	}
	return &model.OrganizationProfile{
		ID: org.ID, Name: org.Name, Description: org.Description, Contacts: org.Contacts, PublishedEventsCount: count,
	}, nil
}

func (s *Service) MyOrganizations(ctx context.Context, userID uuid.UUID) ([]model.Organization, error) {
	if _, err := s.store.UserByID(ctx, userID); err != nil {
		return nil, notFoundAs(err, "Пользователь", userID)
	}
	orgs, err := s.store.OrganizationsOfMember(ctx, userID)
	if orgs == nil {
		orgs = []model.Organization{}
	}
	return orgs, err
}

func (s *Service) PendingOrganizations(ctx context.Context) ([]model.Organization, error) {
	orgs, err := s.store.OrganizationsByStatus(ctx, model.OrgPending)
	if orgs == nil {
		orgs = []model.Organization{}
	}
	return orgs, err
}

// VerifyOrganization approves or rejects an application; approval makes its creator an organizer.
func (s *Service) VerifyOrganization(ctx context.Context, id uuid.UUID, approve bool) (*model.Organization, error) {
	var org *model.Organization
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		var err error
		if org, err = tx.OrganizationByID(ctx, id); err != nil {
			return notFoundAs(err, "Организация", id)
		}
		org.VerificationStatus = model.OrgRejected
		if approve {
			org.VerificationStatus = model.OrgVerified
		}
		if err := tx.SetVerificationStatus(ctx, id, org.VerificationStatus, s.now()); err != nil {
			return err
		}
		if approve {
			return tx.AddRole(ctx, org.CreatedByID, model.RoleOrganizer)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slog.Info("organization verification updated", "id", id, "status", org.VerificationStatus)
	return org, nil
}

// isMember reports organization membership; a nil organization id is never a membership.
func (s *Service) isMember(ctx context.Context, orgID *uuid.UUID, userID uuid.UUID) (bool, error) {
	if orgID == nil {
		return false, nil
	}
	return s.store.IsMember(ctx, *orgID, userID)
}
