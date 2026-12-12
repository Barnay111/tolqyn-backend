// Package web holds the HTTP plumbing shared by all handlers: the response envelope,
// error rendering, request decoding, validation, language and pagination.
package web

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"tolqyn/backend/internal/apperr"
)

// envelope is the former ApiResponse<T>: null message/data are omitted.
type envelope struct {
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	Data      any       `json:"data,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// errorBody is the former ErrorResponse.
type errorBody struct {
	Success          bool              `json:"success"`
	Status           int               `json:"status"`
	Error            string            `json:"error"`
	Message          string            `json:"message"`
	Path             string            `json:"path"`
	ValidationErrors map[string]string `json:"validationErrors,omitempty"`
	Timestamp        time.Time         `json:"timestamp"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("write response", "error", err)
	}
}

// OK answers 200 {"success":true,"data":...}.
func OK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, envelope{Success: true, Data: data, Timestamp: time.Now().UTC()})
}

// OKMsg answers 200 {"success":true,"message":...,"data":...}; data may be nil.
func OKMsg(w http.ResponseWriter, message string, data any) {
	writeJSON(w, http.StatusOK, envelope{Success: true, Message: message, Data: data, Timestamp: time.Now().UTC()})
}

// ErrorStatus writes an error body with an explicit status and message.
func ErrorStatus(w http.ResponseWriter, r *http.Request, status int, message string) {
	writeJSON(w, status, errorBody{
		Status:    status,
		Error:     http.StatusText(status),
		Message:   message,
		Path:      r.URL.Path,
		Timestamp: time.Now().UTC(),
	})
}

// Error renders err: *apperr.Error and *ValidationError keep their status, anything else
// is logged and answered with 500.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	if ve, ok := err.(*ValidationError); ok {
		writeJSON(w, http.StatusBadRequest, errorBody{
			Status:           http.StatusBadRequest,
			Error:            http.StatusText(http.StatusBadRequest),
			Message:          Msg(LangFrom(r.Context()), "validation.error.general", 0),
			Path:             r.URL.Path,
			ValidationErrors: ve.Fields,
			Timestamp:        time.Now().UTC(),
		})
		return
	}
	if ae, ok := apperr.As(err); ok {
		if ae.Status >= 500 {
			slog.Error("request failed", "path", r.URL.Path, "error", err)
		} else {
			slog.Debug("api error", "path", r.URL.Path, "status", ae.Status, "message", ae.Message)
		}
		ErrorStatus(w, r, ae.Status, ae.Message)
		return
	}
	slog.Error("unhandled error", "method", r.Method, "path", r.URL.Path, "error", err)
	ErrorStatus(w, r, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
