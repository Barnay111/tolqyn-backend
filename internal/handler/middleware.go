package handler

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"tolqyn/backend/internal/model"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/web"
)

// recoverer answers 500 in the API's error format when a handler panics.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.Error("panic", "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
				web.ErrorStatus(w, r, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds())
	})
}

// cors allows any origin with credentials, as the former CorsConfiguration did.
func cors(next http.Handler) http.Handler {
	const (
		methods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
		headers = "Authorization, Content-Type, X-Requested-With, Accept-Language"
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Add("Vary", "Origin")
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Add("Vary", "Access-Control-Request-Method")
			h.Add("Vary", "Access-Control-Request-Headers")
			h.Set("Access-Control-Allow-Methods", methods)
			h.Set("Access-Control-Allow-Headers", headers)
			h.Set("Access-Control-Max-Age", "1800")
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// authenticate attaches the principal of a valid "Bearer" token; requests without one stay
// anonymous and are rejected later only where authentication is required.
func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && token != "" {
			if p := h.svc.Authenticate(r.Context(), token); p != nil {
				r = r.WithContext(security.WithPrincipal(r.Context(), p))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// requireAuth answers 401 for anonymous requests (clients then refresh the token or log in).
func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if security.PrincipalFrom(r.Context()) == nil {
			web.ErrorStatus(w, r, http.StatusUnauthorized, "Требуется авторизация")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireRole answers 401 for anonymous requests and 403 without one of the roles.
func requireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !security.PrincipalFrom(r.Context()).HasAnyRole(roles...) {
				web.ErrorStatus(w, r, http.StatusForbidden, "У вас нет прав для выполнения этой операции")
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

var (
	organizerOnly = requireRole(model.RoleOrganizer, model.RoleAdmin)
	moderatorOnly = requireRole(model.RoleAdmin, model.RoleModerator)
	adminOnly     = requireRole(model.RoleAdmin)
)
