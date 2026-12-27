// Package handler maps HTTP routes to services. Paths, access rules and responses follow
// the former Spring controllers and SecurityConfig.
package handler

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/service"
	"tolqyn/backend/internal/web"
	"tolqyn/backend/static"
)

type Handler struct {
	svc     *service.Service
	uploads Uploads
}

// fn is a handler that returns an error instead of writing it.
type fn func(w http.ResponseWriter, r *http.Request) error

func (f fn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := f(w, r); err != nil {
		web.Error(w, r, err)
	}
}

func principal(r *http.Request) *security.Principal { return security.PrincipalFrom(r.Context()) }

func lang(r *http.Request) string { return web.LangFrom(r.Context()) }

// validatable is a request body with Bean-Validation-like rules.
type validatable interface{ Validate(lang string) error }

func decodeValid[T any, P interface {
	*T
	validatable
}](r *http.Request) (*T, error) {
	var body T
	if err := web.DecodeJSON(r, &body); err != nil {
		return nil, err
	}
	if err := P(&body).Validate(lang(r)); err != nil {
		return nil, err
	}
	return &body, nil
}

// Router builds the HTTP handler of the whole server.
func Router(svc *service.Service, uploads Uploads) http.Handler {
	h := &Handler{svc: svc, uploads: uploads}
	r := chi.NewRouter()
	r.Use(recoverer, requestLogger, cors, web.Language, h.authenticate)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		web.ErrorStatus(w, r, http.StatusNotFound, "Ресурс не найден")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		web.ErrorStatus(w, r, http.StatusMethodNotAllowed, "Метод не поддерживается")
	})

	r.Get("/actuator/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"UP"}`))
	})
	r.Handle("/legal/*", legalPages())
	r.Get("/uploads/{name}", h.serveUpload)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Method(http.MethodPost, "/register", fn(h.register))
			r.Method(http.MethodPost, "/login", fn(h.login))
			r.Method(http.MethodPost, "/refresh", fn(h.refresh))
			r.Method(http.MethodPost, "/logout", fn(h.logout))
		})

		r.Method(http.MethodGet, "/cities", fn(h.cities))
		r.Method(http.MethodGet, "/categories", fn(h.categories))
		r.Method(http.MethodGet, "/tags", fn(h.tags))

		r.Method(http.MethodGet, "/events", fn(h.feed))
		r.Method(http.MethodGet, "/events/{id}", fn(h.event))

		r.Route("/organizations", func(r chi.Router) {
			r.With(requireAuth).Method(http.MethodPost, "/", fn(h.createOrganization))
			r.With(requireAuth).Method(http.MethodGet, "/me", fn(h.myOrganizations))
			r.Method(http.MethodGet, "/{id}", fn(h.organizationProfile))
		})

		r.Route("/users/me", func(r chi.Router) {
			r.Use(requireAuth)
			r.Method(http.MethodGet, "/", fn(h.profile))
			r.Method(http.MethodPatch, "/", fn(h.updateProfile))
			r.Method(http.MethodDelete, "/", fn(h.deleteAccount))
			r.Method(http.MethodGet, "/favorites", fn(h.favorites))
			r.Method(http.MethodPost, "/favorites/{eventId}", fn(h.addFavorite))
			r.Method(http.MethodDelete, "/favorites/{eventId}", fn(h.removeFavorite))
		})

		r.Route("/organizer/events", func(r chi.Router) {
			r.Use(organizerOnly)
			r.Method(http.MethodGet, "/", fn(h.myEvents))
			r.Method(http.MethodPost, "/", fn(h.createEvent))
			r.Method(http.MethodPatch, "/{id}", fn(h.updateEvent))
			r.Method(http.MethodPost, "/{id}/submit", fn(h.submitEvent))
		})
		r.With(organizerOnly).Method(http.MethodPost, "/organizer/uploads", fn(h.uploadImage))

		r.Route("/admin", func(r chi.Router) {
			r.Use(moderatorOnly)
			r.Method(http.MethodGet, "/events/pending", fn(h.pendingEvents))
			r.Method(http.MethodPost, "/events/{id}/approve", fn(h.approveEvent))
			r.Method(http.MethodPost, "/events/{id}/reject", fn(h.rejectEvent))
			r.Method(http.MethodGet, "/organizations/pending", fn(h.pendingOrganizations))
			r.Method(http.MethodPatch, "/organizations/{id}/verify", fn(h.verifyOrganization))

			// admin cabinet: every event, publish at once, take down, delete
			r.Group(func(r chi.Router) {
				r.Use(adminOnly)
				r.Method(http.MethodGet, "/events", fn(h.adminEvents))
				r.Method(http.MethodGet, "/events/counts", fn(h.adminEventCounts))
				r.Method(http.MethodPost, "/events/{id}/publish", fn(h.publishEvent))
				r.Method(http.MethodPost, "/events/{id}/unpublish", fn(h.unpublishEvent))
				r.Method(http.MethodDelete, "/events/{id}", fn(h.deleteEvent))
			})
		})
	})

	// "/users/me" and "/users/me/" are the same resource (chi mounts the sub-router root as "/").
	return stripTrailingSlash(r)
}

// stripTrailingSlash makes "/api/v1/organizations/" and "/api/v1/organizations" equivalent.
func stripTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p := r.URL.Path; len(p) > 1 && strings.HasSuffix(p, "/") && strings.HasPrefix(p, "/api/") {
			r.URL.Path = strings.TrimSuffix(p, "/")
		}
		next.ServeHTTP(w, r)
	})
}

// legalPages serves the embedded HTML files; directories are not listed.
func legalPages() http.Handler {
	files := http.FileServerFS(static.FS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(static.FS, name); err != nil || info.IsDir() {
			web.ErrorStatus(w, r, http.StatusNotFound, "Ресурс не найден")
			return
		}
		files.ServeHTTP(w, r)
	})
}
