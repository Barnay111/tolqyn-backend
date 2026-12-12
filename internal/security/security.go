// Package security issues and verifies JWT access tokens, hashes passwords and carries the
// authenticated principal through the request context.
package security

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// TokenProvider signs access tokens exactly like the former jjwt setup: the secret is
// base64-decoded and the HMAC strength follows the key length (48 bytes → HS384), so tokens
// issued by the Java backend stay valid after the switch.
type TokenProvider struct {
	key    []byte
	method jwt.SigningMethod
	ttl    time.Duration
}

func NewTokenProvider(base64Secret string, ttl time.Duration) (*TokenProvider, error) {
	key, err := base64.StdEncoding.DecodeString(base64Secret)
	if err != nil {
		return nil, fmt.Errorf("JWT_SECRET must be base64: %w", err)
	}
	var method jwt.SigningMethod
	switch {
	case len(key) >= 64:
		method = jwt.SigningMethodHS512
	case len(key) >= 48:
		method = jwt.SigningMethodHS384
	case len(key) >= 32:
		method = jwt.SigningMethodHS256
	default:
		return nil, errors.New("JWT_SECRET must decode to at least 32 bytes")
	}
	return &TokenProvider{key: key, method: method, ttl: ttl}, nil
}

type accessClaims struct {
	Email string `json:"email"`
	Roles string `json:"roles"`
	jwt.RegisteredClaims
}

func (p *TokenProvider) Generate(userID uuid.UUID, email string, roles []string) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Email: email,
		Roles: strings.Join(roles, ","),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.ttl)),
		},
	}
	return jwt.NewWithClaims(p.method, claims).SignedString(p.key)
}

// Parse verifies the signature and expiry and returns the user id (the subject).
func (p *TokenProvider) Parse(token string) (uuid.UUID, error) {
	claims := &accessClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) { return p.key, nil },
		jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"}), jwt.WithExpirationRequired())
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(claims.Subject)
}

// HashPassword uses bcrypt cost 10, compatible with Spring's BCryptPasswordEncoder.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(h), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Principal is the authenticated user of a request.
type Principal struct {
	ID    uuid.UUID
	Email string
	Roles []string
}

func (p *Principal) HasRole(role string) bool {
	if p == nil {
		return false
	}
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func (p *Principal) HasAnyRole(roles ...string) bool {
	for _, r := range roles {
		if p.HasRole(r) {
			return true
		}
	}
	return false
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the authenticated user or nil for anonymous requests.
func PrincipalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey{}).(*Principal)
	return p
}
