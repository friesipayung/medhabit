package auth

import (
	"strings"
	"testing"
)

func TestHashPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("format PHC salah: %s", hash)
	}
	if strings.Contains(hash, "rahasia123") {
		t.Fatal("hash memuat password asli")
	}
	if !VerifyPassword("rahasia123", hash) {
		t.Fatal("password benar ditolak")
	}
	if VerifyPassword("salah123", hash) {
		t.Fatal("password salah diterima")
	}
	for _, bad := range []string{"", "bukan-hash", "$argon2id$v=19$m=1,t=1,p=1$xx$yy", "$argon2i$v=19$m=32768,t=3,p=1$xx$yy"} {
		if VerifyPassword("rahasia123", bad) {
			t.Fatalf("hash rusak diterima: %q", bad)
		}
	}
}
