package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"tolqyn/backend/internal/apperr"
	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

type RegisterRequest struct {
	Email             *string    `json:"email"`
	Password          *string    `json:"password"`
	FullName          *string    `json:"fullName"`
	CityID            *uuid.UUID `json:"cityId"`
	PreferredLanguage *string    `json:"preferredLanguage"`
}

func (r *RegisterRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("email", r.Email, "Email не должен быть пустым")
	v.Email("email", r.Email, "Некорректный формат email")
	v.NotBlank("password", r.Password, "Пароль не должен быть пустым")
	v.LenBetween("password", r.Password, 6, 100, "Длина пароля должна быть от 6 до 100 символов")
	v.NotBlank("fullName", r.FullName, "Полное имя не должно быть пустым")
	v.MaxLen("fullName", r.FullName, 150, "Максимальная длина имени 150 символов")
	v.MaxLen("preferredLanguage", r.PreferredLanguage, 10, "Код языка не должен превышать 10 символов")
	return v.Err()
}

type LoginRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

func (r *LoginRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("email", r.Email, "Email не должен быть пустым")
	v.Email("email", r.Email, "Некорректный формат email")
	v.NotBlank("password", r.Password, "Пароль не должен быть пустым")
	return v.Err()
}

type RefreshTokenRequest struct {
	RefreshToken *string `json:"refreshToken"`
}

func (r *RefreshTokenRequest) Validate(lang string) error {
	v := web.NewValidator(lang)
	v.NotBlank("refreshToken", r.RefreshToken, "Refresh token не должен быть пустым")
	return v.Err()
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*model.AuthResponse, error) {
	var resp *model.AuthResponse
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		email := normalizeEmail(*req.Email)
		exists, err := tx.EmailExists(ctx, email)
		if err != nil {
			return err
		}
		if exists {
			return apperr.Conflict("Пользователь с таким email уже зарегистрирован")
		}
		var city *model.City
		if req.CityID != nil {
			if city, err = tx.CityByID(ctx, *req.CityID); err != nil {
				return notFoundAs(err, "Город", *req.CityID)
			}
		}
		hash, err := security.HashPassword(*req.Password)
		if err != nil {
			return err
		}
		lang := "RU"
		if req.PreferredLanguage != nil {
			lang = *req.PreferredLanguage
		}
		now := s.now()
		user := &model.User{
			ID: uuid.New(), Email: email, PasswordHash: hash, FullName: strings.TrimSpace(*req.FullName),
			City: city, PreferredLanguage: lang, Status: model.UserActive, Roles: []string{model.RoleUser},
			CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.InsertUser(ctx, user); err != nil {
			if store.IsUniqueViolation(err) {
				return apperr.Conflict("Пользователь с таким email уже зарегистрирован")
			}
			return err
		}
		slog.Info("registered new user", "id", user.ID)
		resp, err = s.issueTokens(ctx, tx, user)
		return err
	})
	return resp, err
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*model.AuthResponse, error) {
	user, err := s.store.UserByEmail(ctx, normalizeEmail(*req.Email))
	if errors.Is(err, store.ErrNotFound) || (err == nil && !security.CheckPassword(user.PasswordHash, *req.Password)) {
		return nil, apperr.Unauthorized("Неверный email или пароль")
	}
	if err != nil {
		return nil, err
	}
	if user.Status != model.UserActive {
		return nil, apperr.Unauthorized("Учётная запись заблокирована")
	}
	var resp *model.AuthResponse
	err = s.store.InTx(ctx, func(tx *store.Store) error {
		resp, err = s.issueTokens(ctx, tx, user)
		return err
	})
	return resp, err
}

func (s *Service) Refresh(ctx context.Context, req RefreshTokenRequest) (*model.AuthResponse, error) {
	token, err := s.store.RefreshTokenByValue(ctx, *req.RefreshToken)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.Unauthorized("Недействительный refresh токен")
	}
	if err != nil {
		return nil, err
	}
	if token.Revoked || token.ExpiresAt.Before(s.now()) {
		if err := s.store.DeleteRefreshToken(ctx, token.ID); err != nil {
			return nil, err
		}
		return nil, apperr.Unauthorized("Срок действия refresh токена истёк или он отозван")
	}
	user, err := s.store.UserByID(ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if user.Status != model.UserActive {
		return nil, apperr.Unauthorized("Учётная запись заблокирована")
	}
	access, err := s.tokens.Generate(user.ID, user.Email, user.Roles)
	if err != nil {
		return nil, err
	}
	newValue := uuid.NewString()
	if err := s.store.RotateRefreshToken(ctx, token.ID, newValue, s.now().Add(s.refreshTTL)); err != nil {
		return nil, err
	}
	return authResponse(user, access, newValue), nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.store.RevokeRefreshToken(ctx, refreshToken)
}

// issueTokens creates an access token and a new refresh token; older refresh tokens of the
// user are dropped (one active session per user, as before).
func (s *Service) issueTokens(ctx context.Context, tx *store.Store, user *model.User) (*model.AuthResponse, error) {
	access, err := s.tokens.Generate(user.ID, user.Email, user.Roles)
	if err != nil {
		return nil, err
	}
	if err := tx.DeleteRefreshTokensOfUser(ctx, user.ID); err != nil {
		return nil, err
	}
	refresh := &model.RefreshToken{ID: uuid.New(), UserID: user.ID, Token: uuid.NewString(), ExpiresAt: s.now().Add(s.refreshTTL)}
	if err := tx.InsertRefreshToken(ctx, refresh); err != nil {
		return nil, err
	}
	return authResponse(user, access, refresh.Token), nil
}

func authResponse(u *model.User, access, refresh string) *model.AuthResponse {
	roles := u.Roles
	if roles == nil {
		roles = []string{}
	}
	return &model.AuthResponse{
		AccessToken: access, RefreshToken: refresh, TokenType: "Bearer",
		UserID: u.ID, Email: u.Email, FullName: u.FullName, Roles: roles,
	}
}

// Authenticate resolves the user of an access token; nil when the token is invalid or the
// account is no longer active (blocked or deleted users lose access immediately).
func (s *Service) Authenticate(ctx context.Context, token string) *security.Principal {
	id, err := s.tokens.Parse(token)
	if err != nil {
		slog.Debug("invalid JWT", "error", err)
		return nil
	}
	user, err := s.store.UserByID(ctx, id)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			slog.Error("load user for token", "error", err)
		}
		return nil
	}
	if user.Status != model.UserActive {
		return nil
	}
	return &security.Principal{ID: user.ID, Email: user.Email, Roles: user.Roles}
}

// notFoundAs maps store.ErrNotFound to the "<resource> не найден по id: '<id>'" error.
func notFoundAs(err error, resource string, id uuid.UUID) error {
	if errors.Is(err, store.ErrNotFound) {
		return apperr.NotFound(resource, "id", id)
	}
	return err
}
