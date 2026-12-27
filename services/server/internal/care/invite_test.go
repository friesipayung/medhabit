package care

import (
	"strings"
	"testing"
)

func TestInviteCodeFormat(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		code, err := newInviteCode()
		if err != nil {
			t.Fatalf("newInviteCode: %v", err)
		}
		if len(code) != inviteCodeLength {
			t.Fatalf("panjang kode salah: %q", code)
		}
		if !validInviteCode(code) {
			t.Fatalf("kode memakai karakter terlarang: %q", code)
		}
		if seen[code] {
			t.Fatalf("kode berulang dalam 200 percobaan: %q", code)
		}
		seen[code] = true
	}
}

func TestNormalizeAndValidateInviteCode(t *testing.T) {
	if got := normalizeInviteCode(" k7m-2qx "); got != "K7M2QX" {
		t.Fatalf("normalize salah: %q", got)
	}
	if !validInviteCode("K7M2QX") {
		t.Fatal("K7M2QX harus valid")
	}
	if validInviteCode("K7M2Q") || validInviteCode("K7M2QX1") {
		t.Fatal("panjang selain 6 harus tidak valid")
	}
	if validInviteCode("K7M2Q0") {
		t.Fatal("angka 0 tidak ada di alfabet")
	}
}

func TestInviteHashUsesPepper(t *testing.T) {
	a := []byte(strings.Repeat("a", 32))
	b := []byte(strings.Repeat("b", 32))
	if hashInviteCode(a, "k7m2qx") != hashInviteCode(a, "K7M-2QX") {
		t.Fatal("normalisasi kode harus menghasilkan hash sama")
	}
	if hashInviteCode(a, "K7M2QX") == hashInviteCode(b, "K7M2QX") {
		t.Fatal("pepper berbeda harus menghasilkan hash berbeda")
	}
	if hashInviteCode(a, "K7M2QX") == hashInviteToken(a, "K7M2QX") {
		t.Fatal("domain code dan token harus dipisah")
	}
}

func TestInviteTokenAndQRPayload(t *testing.T) {
	token, err := newInviteToken()
	if err != nil {
		t.Fatalf("newInviteToken: %v", err)
	}
	if len(token) < 40 {
		t.Fatalf("token terlalu pendek: %q", token)
	}
	if got := inviteQRPayload(token); !strings.HasPrefix(got, "medhabit://invite?token=") {
		t.Fatalf("qr payload salah: %q", got)
	}
}

func TestInverseRelation(t *testing.T) {
	cases := map[string]string{
		"parent": "child", "child": "parent", "spouse": "spouse",
		"sibling": "sibling", "friend": "friend", "cadre": "cadre",
		"other": "other", "": "other",
	}
	for in, want := range cases {
		if got := inverseRelation(in); got != want {
			t.Fatalf("inverseRelation(%q) = %q, mau %q", in, got, want)
		}
	}
}
