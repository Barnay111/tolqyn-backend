package handler

import (
	"net/http"
	"strings"

	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/web"
)

func (h *Handler) adminEvents(w http.ResponseWriter, r *http.Request) error {
	q := web.NewQuery(r)
	status := q.Enum("status", model.PubDraft, model.PubPendingReview, model.PubPublished, model.PubRejected, model.PubArchived)
	page := q.Page(50)
	if err := q.Err(); err != nil {
		return err
	}
	result, err := h.svc.AdminEvents(r.Context(), status, strings.TrimSpace(r.URL.Query().Get("q")), page)
	return respond(w, result, err)
}

func (h *Handler) publishEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	resp, err := h.svc.PublishEvent(r.Context(), principal(r).ID, id)
	return respondMsg(w, "Мероприятие опубликовано", resp, err)
}

func (h *Handler) unpublishEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	resp, err := h.svc.UnpublishEvent(r.Context(), principal(r).ID, id)
	return respondMsg(w, "Мероприятие снято с публикации", resp, err)
}

func (h *Handler) deleteEvent(w http.ResponseWriter, r *http.Request) error {
	id, err := web.PathUUID(r, "id")
	if err != nil {
		return err
	}
	if err := h.svc.DeleteEvent(r.Context(), principal(r).ID, id); err != nil {
		return err
	}
	web.OKMsg(w, "Мероприятие удалено", nil)
	return nil
}
