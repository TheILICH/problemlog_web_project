package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "0123456789abcdef0123456789abcdef"

func TestPassword(t *testing.T) {
	h, err := HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	if h == "password123" {
		t.Fatal("hash must not be the plain password")
	}
	if !CheckPassword(h, "password123") {
		t.Error("right password rejected")
	}
	if CheckPassword(h, "password124") {
		t.Error("wrong password accepted")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	tk := NewTokens(secret)
	s, exp, err := tk.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(exp) < TokenTTL-time.Minute {
		t.Errorf("expiry too short: %v", exp)
	}
	id, err := tk.Parse(s)
	if err != nil || id != 42 {
		t.Fatalf("Parse = %d, %v", id, err)
	}
}

func TestTokenRejected(t *testing.T) {
	tk := NewTokens(secret)
	s, _, _ := tk.Issue(1)

	other := NewTokens("another-secret-another-secret-123")
	if _, err := other.Parse(s); err == nil {
		t.Error("token signed with another secret accepted")
	}
	if _, err := tk.Parse(s + "x"); err == nil {
		t.Error("tampered token accepted")
	}

	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	})
	es, _ := expired.SignedString([]byte(secret))
	if _, err := tk.Parse(es); err == nil {
		t.Error("expired token accepted")
	}

	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   "1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	ns, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := tk.Parse(ns); err == nil {
		t.Error("alg=none token accepted")
	}
}
