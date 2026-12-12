// Package service implements the business rules of the API on top of the store.
package service

import (
	"strings"
	"time"

	"tolqyn/backend/internal/cache"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/store"
)

type Service struct {
	store      *store.Store
	cache      *cache.Cache
	tokens     *security.TokenProvider
	refreshTTL time.Duration
	now        func() time.Time
}

func New(st *store.Store, c *cache.Cache, tokens *security.TokenProvider, refreshTTL time.Duration) *Service {
	return &Service{store: st, cache: c, tokens: tokens, refreshTTL: refreshTTL, now: func() time.Time { return time.Now().UTC() }}
}

// trimPtr trims a present string.
func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

// blankToNil trims and turns blank strings into nil.
func blankToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return trimPtr(s)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
