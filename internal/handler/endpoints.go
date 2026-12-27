package handler

import (
	"net/http"

	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/service"
	"tolqyn/backend/internal/store"
	"tolqyn/backend/internal/web"
)

// --- auth ---

func (h *Handler) register(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.RegisterRequest](r)
	if err != nil {
		return err
	}
	resp, err := h.svc.Register(r.Context(), *req)
	if err != nil {
		return err
	}
	web.OKMsg(w, "Пользователь успешно зарегистрирован", resp)
	return nil
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.LoginRequest](r)
	if err != nil {
		return err
	}
	resp, err := h.svc.Login(r.Context(), *req)
	if err != nil {
		return err
	}
	web.OKMsg(w, "Успешная авторизация", resp)
	return nil
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.RefreshTokenRequest](r)
	if err != nil {
		return err
	}
	resp, err := h.svc.Refresh(r.Context(), *req)
	if err != nil {
		return err
	}
	web.OKMsg(w, "Токен успешно обновлён", resp)
	return nil
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.RefreshTokenRequest](r)
	if err != nil {
		return err
	}
	if err := h.svc.Logout(r.Context(), *req.RefreshToken); err != nil {
		return err
	}
	web.OKMsg(w, "Выход выполнен успешно", nil)
	return nil
}

// --- reference data ---

func (h *Handler) cities(w http.ResponseWriter, r *http.Request) error {
	list, err := h.svc.Cities(r.Context())
	return respond(w, list, err)
}

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) error {
	list, err := h.svc.Categories(r.Context())
	return respond(w, list, err)
}

func (h *Handler) tags(w http.ResponseWriter, r *http.Request) error {
	list, err := h.svc.Tags(r.Context())
	return respond(w, list, err)
}

func respond[T any](w http.ResponseWriter, data T, err error) error {
	if err != nil {
		return err
	}
	web.OK(w, data)
	return nil
}

func respondMsg[T any](w http.ResponseWriter, msg string, data T, err error) error {
	if err != nil {
		return err
	}
	web.OKMsg(w, msg, data)
	return nil
}

// --- public events ---

func (h *Handler) feed(w http.ResponseWriter, r *http.Request) error {
	q := web.NewQuery(r)
	f := store.EventFilter{
		CityID:         q.UUID("cityId"),
		CityCode:       q.String("cityCode"),
		CategoryID:     q.UUID("categoryId"),
		OrganizationID: q.UUID("organizationId"),
		Format:         q.Enum("format", model.EventFormats...),
		Audience:       q.Enum("audience", model.TargetAudiences...),
		StartFrom:      q.Time("startDateFrom"),
		StartTo:        q.Time("startDateTo"),
		ActiveFrom:     q.Time("activeFrom"),
		ActiveTo:       q.Time("activeTo"),
	}
	isTrue := func(b *bool) bool { return b != nil && *b }
	f.FreeOnly = isTrue(q.Bool("free"))
	f.HasCertificate = isTrue(q.Bool("hasCertificate"))
	f.HasPrizes = isTrue(q.Bool("hasPrizes"))
	f.OpenRegistrationOnly = isTrue(q.Bool("openRegistrationOnly"))
	if kw := q.String("keyword"); kw != nil {
		f.Keyword = *kw
	}
	page := q.Page(20)
	sortBy, desc := q.Sort("startAt,asc")
	if err := q.Err(); err != nil {
		return err
	}
	result, err := h.svc.PublicFeed(r.Context(), service.FeedQuery{Filter: f, SortBy: sortBy, SortDesc: desc, Page: page})
	return respond(w, result, err)
}

func (h *Handler) event(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	resp, err := h.svc.EventByID(r.Context(), principal(r), id)
	return respond(w, resp, err)
}

// --- organizations ---

func (h *Handler) createOrganization(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.CreateOrganizationRequest](r)
	if err != nil {
		return err
	}
	org, err := h.svc.CreateOrganization(r.Context(), principal(r).ID, *req)
	return respondMsg(w, "Заявка на создание организации отправлена", org, err)
}

func (h *Handler) myOrganizations(w http.ResponseWriter, r *http.Request) error {
	orgs, err := h.svc.MyOrganizations(r.Context(), principal(r).ID)
	return respond(w, orgs, err)
}

func (h *Handler) organizationProfile(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	profile, err := h.svc.OrganizationProfile(r.Context(), id)
	return respond(w, profile, err)
}

// --- current user ---

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) error {
	p, err := h.svc.Profile(r.Context(), principal(r).ID)
	return respond(w, p, err)
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) error {
	req, err := decodeValid[service.UpdateProfileRequest](r)
	if err != nil {
		return err
	}
	p, err := h.svc.UpdateProfile(r.Context(), principal(r).ID, *req)
	return respondMsg(w, "Профиль успешно обновлен", p, err)
}

func (h *Handler) deleteAccount(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteAccount(r.Context(), principal(r).ID); err != nil {
		return err
	}
	web.OKMsg(w, "Аккаунт удалён", nil)
	return nil
}

func (h *Handler) favorites(w http.ResponseWriter, r *http.Request) error {
	q := web.NewQuery(r)
	page := q.Page(20)
	if err := q.Err(); err != nil {
		return err
	}
	result, err := h.svc.Favorites(r.Context(), principal(r).ID, page)
	return respond(w, result, err)
}

func (h *Handler) addFavorite(w http.ResponseWriter, r *http.Request) error {
	eventID, err := web.PathUUID(r, "eventId")
	if err != nil {
		return err
	}
	if err := h.svc.AddFavorite(r.Context(), principal(r).ID, eventID); err != nil {
		return err
	}
	web.OKMsg(w, "Мероприятие добавлено в избранное", nil)
	return nil
}

func (h *Handler) removeFavorite(w http.ResponseWriter, r *http.Request) error {
	eventID, err := web.PathUUID(r, "eventId")
	if err != nil {
		return err
	}
	if err := h.svc.RemoveFavorite(r.Context(), principal(r).ID, eventID); err != nil {
		return err
	}
	web.OKMsg(w, "Мероприятие удалено из избранного", nil)
	return nil
}

// --- organizer cabinet ---

func (h *Handler) myEvents(w http.ResponseWriter, r *http.Request) error {
	q := web.NewQuery(r)
	orgID := q.UUID("organizationId")
	if err := q.Err(); err != nil {
		return err
	}
	list, err := h.svc.MyEvents(r.Context(), principal(r), orgID)
	return respond(w, list, err)
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) error {
	var req service.EventRequest
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := req.ValidateCreate(lang(r)); err != nil {
		return err
	}
	resp, err := h.svc.CreateEvent(r.Context(), principal(r), req)
	return respondMsg(w, "Мероприятие успешно создано (черновик)", resp, err)
}

func (h *Handler) updateEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	var req service.EventRequest
	if err := web.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := req.ValidateUpdate(lang(r)); err != nil {
		return err
	}
	resp, err := h.svc.UpdateEvent(r.Context(), principal(r), id, req)
	return respondMsg(w, "Мероприятие успешно обновлено", resp, err)
}

func (h *Handler) submitEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	resp, err := h.svc.SubmitEvent(r.Context(), principal(r), id)
	return respondMsg(w, "Мероприятие отправлено на модерацию", resp, err)
}

// --- moderation ---

func (h *Handler) pendingEvents(w http.ResponseWriter, r *http.Request) error {
	q := web.NewQuery(r)
	page := q.Page(20)
	if err := q.Err(); err != nil {
		return err
	}
	result, err := h.svc.PendingEvents(r.Context(), page)
	return respond(w, result, err)
}

func (h *Handler) approveEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	resp, err := h.svc.ApproveEvent(r.Context(), principal(r).ID, id)
	return respondMsg(w, "Мероприятие успешно одобрено и опубликовано", resp, err)
}

func (h *Handler) rejectEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	req, err := decodeValid[service.RejectEventRequest](r)
	if err != nil {
		return err
	}
	resp, err := h.svc.RejectEvent(r.Context(), principal(r).ID, id, *req.Reason)
	return respondMsg(w, "Публикация мероприятия отклонена", resp, err)
}

func (h *Handler) pendingOrganizations(w http.ResponseWriter, r *http.Request) error {
	orgs, err := h.svc.PendingOrganizations(r.Context())
	return respond(w, orgs, err)
}

func (h *Handler) verifyOrganization(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	q := web.NewQuery(r)
	approve := q.RequiredBool("approve")
	if err := q.Err(); err != nil {
		return err
	}
	msg := "Заявка организации отклонена"
	if approve {
		msg = "Организация верифицирована"
	}
	org, err := h.svc.VerifyOrganization(r.Context(), id, approve)
	return respondMsg(w, msg, org, err)
}
