package web

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

// ValidationError is answered with 400 and a field → message map, like Bean Validation.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "validation failed" }

// Validator collects field errors. Messages may be i18n keys (resolved for the request
// language) or fixed texts.
type Validator struct {
	lang   string
	fields map[string]string
}

func NewValidator(lang string) *Validator { return &Validator{lang: lang, fields: map[string]string{}} }

func (v *Validator) add(field, msg string, max int) {
	if _, exists := v.fields[field]; !exists {
		v.fields[field] = Msg(v.lang, msg, max)
	}
}

// Err returns nil when nothing failed.
func (v *Validator) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

// NotBlank: the value must be present and contain a non-space character.
func (v *Validator) NotBlank(field string, s *string, msg string) {
	if s == nil || isBlank(*s) {
		v.add(field, msg, 0)
	}
}

// MaxLen: when present, at most max characters.
func (v *Validator) MaxLen(field string, s *string, max int, msg string) {
	if s != nil && utf8.RuneCountInString(*s) > max {
		v.add(field, msg, max)
	}
}

// LenBetween: when present, between min and max characters.
func (v *Validator) LenBetween(field string, s *string, min, max int, msg string) {
	if s == nil {
		return
	}
	if n := utf8.RuneCountInString(*s); n < min || n > max {
		v.add(field, msg, max)
	}
}

// Email: when present and non-empty, a plain address (no display name).
func (v *Validator) Email(field string, s *string, msg string) {
	if s == nil || *s == "" {
		return
	}
	addr, err := mail.ParseAddress(*s)
	if err != nil || addr.Address != *s || addr.Name != "" {
		v.add(field, msg, 0)
	}
}

// Check adds msg when ok is false.
func (v *Validator) Check(ok bool, field, msg string, max int) {
	if !ok {
		v.add(field, msg, max)
	}
}
