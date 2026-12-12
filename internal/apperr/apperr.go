// Package apperr defines the errors services return to handlers. Each carries the HTTP status
// and the user-facing message, matching the former Spring exception hierarchy.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

func New(status int, message string) *Error { return &Error{Status: status, Message: message} }

func BadRequest(msg string) *Error   { return New(http.StatusBadRequest, msg) }
func Unauthorized(msg string) *Error { return New(http.StatusUnauthorized, msg) }
func Forbidden(msg string) *Error    { return New(http.StatusForbidden, msg) }
func Conflict(msg string) *Error     { return New(http.StatusConflict, msg) }
func NotFoundMsg(msg string) *Error  { return New(http.StatusNotFound, msg) }

// NotFound reproduces "%s не найден по %s: '%s'" from ResourceNotFoundException.
func NotFound(resource, field string, value any) *Error {
	return New(http.StatusNotFound, fmt.Sprintf("%s не найден по %s: '%v'", resource, field, value))
}

// As extracts an *Error from err.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}
