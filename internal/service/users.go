package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"tolqyn/backend/internal/cache"
	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

type UpdateProfileRequest struct {
	FullName          *string    `json:"fullName"`
	CityID            *uuid.UUID `json:"cityId"`
	PreferredLanguage *string    `json:"preferredLanguage"`
}

func (r *UpdateProfileRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.MaxLen("fullName", r.FullName, 150, "Максимальная длина имени 150 символов")
	v.MaxLen("preferredLanguage", r.PreferredLanguage, 10, "Код языка не должен превышать 10 символов")
	return v.Err()
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*model.UserProfileResponse, error) {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return nil, notFoundAs(err, "Пользователь", userID)
	}
	p := user.Profile()
	return &p, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateProfileRequest) (*model.UserProfileResponse, error) {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return nil, notFoundAs(err, "Пользователь", userID)
	}
	if req.FullName != nil && strings.TrimSpace(*req.FullName) != "" {
		user.FullName = strings.TrimSpace(*req.FullName)
	}
	if req.CityID != nil {
		city, err := s.store.CityByID(ctx, *req.CityID)
		if err != nil {
			return nil, notFoundAs(err, "Город", *req.CityID)
		}
		user.City = city
	}
	if req.PreferredLanguage != nil && strings.TrimSpace(*req.PreferredLanguage) != "" {
		user.PreferredLanguage = *req.PreferredLanguage
	}
	user.UpdatedAt = s.now()
	if err := s.store.SaveUser(ctx, user); err != nil {
		return nil, err
	}
	p := user.Profile()
	return &p, nil
}

// DeleteAccount fulfils the App Store / Google Play account deletion requirement. The users
// row stays because published events, organizations and moderation history reference it;
// personal data is anonymized and sessions, favorites and memberships are removed. The email
// is freed, so the person can register again.
func (s *Service) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	return s.store.InTx(ctx, func(tx *store.Store) error {
		user, err := tx.UserByID(ctx, userID)
		if err != nil {
			return notFoundAs(err, "Пользователь", userID)
		}
		for _, del := range []func(context.Context, uuid.UUID) error{
			tx.DeleteRefreshTokensOfUser, tx.DeleteFavoritesOfUser, tx.DeleteMemberships, tx.DeleteRoles,
		} {
			if err := del(ctx, userID); err != nil {
				return err
			}
		}
		user.Email = "deleted-" + userID.String() + "@deleted.invalid"
		user.FullName = "Удалённый пользователь"
		user.PasswordHash = "!deleted" // not a bcrypt hash: no password matches it
		user.City = nil
		user.Status = model.UserDeleted
		user.UpdatedAt = s.now()
		if err := tx.SaveUser(ctx, user); err != nil {
			return err
		}
		slog.Info("account deleted", "id", userID)
		return nil
	})
}

const referenceTTL = time.Hour

func (s *Service) Cities(ctx context.Context) ([]model.City, error) {
	return cache.Remember(ctx, s.cache, "cities", referenceTTL, s.store.Cities)
}

func (s *Service) Categories(ctx context.Context) ([]model.Category, error) {
	return cache.Remember(ctx, s.cache, "categories", referenceTTL, s.store.Categories)
}

func (s *Service) Tags(ctx context.Context) ([]model.Tag, error) {
	return cache.Remember(ctx, s.cache, "tags", referenceTTL, s.store.Tags)
}
