package security

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// The default secret decodes to 48 bytes, which jjwt signed with HS384; tokens issued by the
// Java backend must stay valid, so the same algorithm has to be chosen.
func TestTokenProviderMatchesJJWT(t *testing.T) {
	p, err := NewTokenProvider("404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if p.method.Alg() != "HS384" {
		t.Fatalf("alg = %s, want HS384", p.method.Alg())
	}
	id := uuid.New()
	token, err := p.Generate(id, "a@b.kz", []string{"ROLE_USER"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Parse(token)
	if err != nil || got != id {
		t.Fatalf("Parse = %v, %v", got, err)
	}
	expired, _ := NewTokenProvider("404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970", -time.Minute)
	old, _ := expired.Generate(id, "a@b.kz", nil)
	if _, err := p.Parse(old); err == nil {
		t.Fatal("expired token accepted")
	}
	if _, err := NewTokenProvider("c2hvcnQ=", time.Hour); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestPasswordCompatibleWithSpringBCrypt(t *testing.T) {
	// hash of Admin123! produced by Spring's BCryptPasswordEncoder
	const springHash = "$2a$10$1mIDinGaKk6xHUGknZ/mg.D.0Gz2ApgJljTHY8cEsuq75Yq7wvB9q"
	if !CheckPassword(springHash, "Admin123!") || CheckPassword(springHash, "admin123!") {
		t.Fatal("bcrypt mismatch")
	}
	if CheckPassword("!deleted", "anything") {
		t.Fatal("anonymized hash must never match")
	}
}
