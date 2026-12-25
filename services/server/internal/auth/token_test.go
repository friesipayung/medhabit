package auth

import (
	"strings"
	"testing"
	"time"
)

func TestAccessToken(t *testing.T) {
	secret := strings.Repeat("x", 32)
	m := NewTokenManager(secret)
	token, err := m.SignAccess("user-1", "session-1", "user")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.VerifyAccess(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" || claims.SID != "session-1" || claims.Role != "user" {
		t.Fatalf("claims salah: %+v", claims)
	}
	if _, err := NewTokenManager(strings.Repeat("y", 32)).VerifyAccess(token); err == nil {
		t.Fatal("secret salah diterima")
	}
	if _, err := m.VerifyAccess(token + "x"); err == nil {
		t.Fatal("token rusak diterima")
	}
}

func TestAccessTokenExpired(t *testing.T) {
	m := NewTokenManager(strings.Repeat("x", 32))
	m.now = func() time.Time { return time.Now().Add(-time.Hour) }
	token, err := m.SignAccess("user-1", "session-1", "user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.VerifyAccess(token); err == nil {
		t.Fatal("token kedaluwarsa diterima")
	}
}

func TestRefreshTokenHash(t *testing.T) {
	token, hash, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 40 || len(hash) != 64 {
		t.Fatalf("panjang token/hash salah: %d/%d", len(token), len(hash))
	}
	if HashRefreshToken(token) != hash {
		t.Fatal("hash tidak konsisten")
	}
	token2, _, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if token == token2 {
		t.Fatal("token berulang")
	}
}
