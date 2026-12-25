package auth

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
)

func TestServiceIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := migrate.Up(ctx, dsn); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer pool.Close()
	svc := NewService(pool, strings.Repeat("s", 32))
	email := fmt.Sprintf("integration-%d@example.com", time.Now().UnixNano())
	password := "rahasia123"

	reg, err := svc.Register(ctx, "Pengguna Uji", strings.ToUpper(email), password)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if reg.User.ID == "" || reg.AccessToken == "" || reg.RefreshToken == "" || reg.ExpiresIn != 900 {
		t.Fatalf("hasil register tidak lengkap: %+v", reg)
	}
	if parsed, err := uuid.Parse(reg.User.ID); err != nil || parsed.Version() != 7 {
		t.Fatalf("id user bukan UUIDv7: %v %v", reg.User.ID, err)
	}
	if reg.User.Email != email {
		t.Fatalf("email tidak dinormalisasi: %q", reg.User.Email)
	}
	var relation string
	var isSelf bool
	if err := pool.QueryRow(ctx, `SELECT relation, is_self FROM patients WHERE id = $1`, reg.User.ID).Scan(&relation, &isSelf); err != nil {
		t.Fatalf("profil diri tidak dibuat: %v", err)
	}
	if relation != "self" || !isSelf {
		t.Fatalf("profil diri salah: %s %v", relation, isSelf)
	}
	if _, err := svc.Register(ctx, "Duplikat", email, password); err == nil {
		t.Fatal("register email duplikat harus gagal")
	} else if app, ok := apperr.As(err); !ok || app.Code != "CONFLICT" {
		t.Fatalf("kode duplikat salah: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, reg.User.ID)

	deviceID := uuid.NewString()
	login, err := svc.Login(ctx, email, password, &Device{ID: deviceID, Name: "Uji", Platform: "linux"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if login.RefreshToken == reg.RefreshToken {
		t.Fatal("refresh token login harus baru")
	}
	if _, err := svc.Login(ctx, email, "salah-sekali", nil); err == nil {
		t.Fatal("login password salah harus gagal")
	} else if app, ok := apperr.As(err); !ok || app.Code != "UNAUTHENTICATED" {
		t.Fatalf("kode login salah: %v", err)
	}

	rotated, err := svc.Refresh(ctx, login.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if rotated.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token tidak dirotasi")
	}
	if _, err := svc.Refresh(ctx, login.RefreshToken); err == nil {
		t.Fatal("refresh token lama harus ditolak")
	}
	if _, err := svc.Refresh(ctx, rotated.RefreshToken); err == nil {
		t.Fatal("semua sesi harus dicabut setelah reuse terdeteksi")
	}

	login2, err := svc.Login(ctx, email, password, nil)
	if err != nil {
		t.Fatalf("login ulang: %v", err)
	}
	me, err := svc.Me(ctx, login2.User.ID)
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	if me.User.Email != email || me.Settings.SnoozeMinutes == nil {
		t.Fatalf("me salah: %+v", me)
	}
	displayName := "Nama Baru"
	tz := "Asia/Makassar"
	updated, err := svc.UpdateMe(ctx, login2.User.ID, UpdateMeInput{DisplayName: &displayName, Timezone: &tz})
	if err != nil {
		t.Fatalf("update me: %v", err)
	}
	if updated.User.DisplayName != displayName || updated.User.Timezone != tz || updated.Settings.Timezone != tz {
		t.Fatalf("update me tidak tersimpan: %+v", updated)
	}

	claims, err := svc.TokenManager().VerifyAccess(login2.AccessToken)
	if err != nil {
		t.Fatalf("verifikasi token: %v", err)
	}
	if err := svc.ChangePassword(ctx, login2.User.ID, claims.SID, password, "baru-rahasia-456"); err != nil {
		t.Fatalf("ganti password: %v", err)
	}
	if _, err := svc.Login(ctx, email, password, nil); err == nil {
		t.Fatal("password lama masih bisa login")
	}
	login3, err := svc.Login(ctx, email, "baru-rahasia-456", nil)
	if err != nil {
		t.Fatalf("login password baru: %v", err)
	}
	if err := svc.Logout(ctx, login3.User.ID, "", login3.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Refresh(ctx, login3.RefreshToken); err == nil {
		t.Fatal("refresh token setelah logout harus gagal")
	}

	// Password salah saat ganti password harus VALIDATION.
	if err := svc.ChangePassword(ctx, login3.User.ID, "", "salah", "baru-rahasia-789"); err == nil {
		t.Fatal("ganti password dengan password lama salah harus gagal")
	} else if app, ok := apperr.As(err); !ok || app.Code != "VALIDATION" {
		t.Fatalf("kode salah: %v", err)
	}

	// email tidak valid dan password pendek ditolak.
	for _, tc := range []struct{ name, email, pass string }{
		{"email", "bukan-email", password},
		{"password", "x@example.com", "pendek"},
		{"nama", "x@example.com", password},
	} {
		dn := "Nama"
		if tc.name == "nama" {
			dn = " "
		}
		if _, err := svc.Register(ctx, dn, tc.email, tc.pass); err == nil {
			t.Fatalf("validasi %s harus gagal", tc.name)
		} else if app, ok := apperr.As(err); !ok || app.Code != "VALIDATION" {
			t.Fatalf("kode validasi %s salah: %v", tc.name, err)
		}
	}

	admin, err := svc.CreateAdmin(ctx, "Admin Uji", fmt.Sprintf("admin-%d@example.com", time.Now().UnixNano()), "admin-rahasia-123", []string{"users", "catalog"})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, admin.ID)
	if admin.Role != "admin" {
		t.Fatalf("role admin salah: %+v", admin)
	}
	var scopes []string
	var adminRole string
	if err := pool.QueryRow(ctx, `SELECT role::text, admin_scope FROM users WHERE id = $1`, admin.ID).Scan(&adminRole, &scopes); err != nil {
		t.Fatalf("baca admin: %v", err)
	}
	if adminRole != "admin" || len(scopes) != 2 || scopes[0] != "users" || scopes[1] != "catalog" {
		t.Fatalf("scope admin salah: %v %v", adminRole, scopes)
	}
	if _, err := svc.CreateAdmin(ctx, "Admin Uji", admin.Email, "admin-rahasia-123", nil); err == nil {
		t.Fatal("admin email duplikat harus gagal")
	}
	if _, err := svc.CreateAdmin(ctx, "Admin Uji", "admin-bad@example.com", "admin-rahasia-123", []string{"super"}); err == nil {
		t.Fatal("scope tidak dikenal harus gagal")
	}
}
