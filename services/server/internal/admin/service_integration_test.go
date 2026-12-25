package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/catalog"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
)

func TestAdminIntegration(t *testing.T) {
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
	authSvc := auth.NewService(pool, strings.Repeat("a", 32))
	suffix := time.Now().UnixNano()
	adminUser, err := authSvc.CreateAdmin(ctx, "Admin Uji", fmt.Sprintf("admin-%d@example.com", suffix), "rahasia123", nil)
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, adminUser.ID)
	target, err := authSvc.Register(ctx, "Target User", fmt.Sprintf("target-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register target: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, target.User.ID)

	svc := NewService(pool)
	login, err := svc.Login(ctx, fmt.Sprintf("admin-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	if login.SessionID == "" || login.RefreshToken == "" || login.User.Role != "admin" {
		t.Fatalf("login result tidak lengkap: %+v", login)
	}
	actor := Actor{ID: login.User.ID, Role: login.User.Role, Scope: login.User.AdminScope}
	if _, err := svc.Authenticate(ctx, login.User.ID, login.SessionID); err != nil {
		t.Fatalf("authenticate admin: %v", err)
	}
	// Refresh merotasi token; token lama tidak boleh dipakai lagi.
	refreshed, err := svc.Refresh(ctx, login.RefreshToken)
	if err != nil || refreshed.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh admin: %+v err=%v", refreshed, err)
	}
	if _, err := svc.Refresh(ctx, login.RefreshToken); err == nil {
		t.Fatal("refresh token lama harus ditolak")
	}
	stats, err := svc.GetStats(ctx)
	if err != nil || stats.UsersTotal < 2 || stats.UsersActive < 1 {
		t.Fatalf("stats: %+v err=%v", stats, err)
	}
	users, err := svc.ListUsers(ctx, "target-", "active", "user", 1)
	if err != nil || len(users.Users) < 1 {
		t.Fatalf("list users: %+v err=%v", users, err)
	}
	detail, err := svc.GetUser(ctx, target.User.ID)
	if err != nil || len(detail.Identities) < 1 {
		t.Fatalf("get user: %+v err=%v", detail, err)
	}
	inactive := false
	if _, err := svc.UpdateUser(ctx, actor, target.User.ID, &inactive, "uji nonaktif"); err != nil {
		t.Fatalf("update user: %v", err)
	}
	audits, err := svc.ListAudit(ctx, "", "user.deactivate", "user", "", "", 1)
	if err != nil || audits.Total < 1 {
		t.Fatalf("audit deactivate: %+v err=%v", audits, err)
	}

	// Preset katalog melalui admin dan feed katalog publik.
	name := "Paracetamol Uji"
	dose := decimalFromString(t, "500")
	reason := "uji katalog"
	preset, err := svc.CreatePreset(ctx, actor, PresetInput{
		Name: &name, DoseValue: &dose, Reason: reason,
	})
	if err != nil || preset.Status != "draft" {
		t.Fatalf("create preset: %+v err=%v", preset, err)
	}
	list, err := svc.ListPresets(ctx, "draft", "Paracetamol", 1)
	if err != nil || len(list.Presets) < 1 {
		t.Fatalf("list preset admin: %+v err=%v", list, err)
	}
	newName := "Paracetamol Uji 500"
	updated, err := svc.UpdatePreset(ctx, actor, preset.ID, PresetInput{
		Name: &newName, DefaultSchedule: rawJSON(t, map[string]any{"pattern": "daily"}), Reason: "revisi"})
	if err != nil || updated.Name != newName {
		t.Fatalf("update preset: %+v err=%v", updated, err)
	}
	published, err := svc.PublishPreset(ctx, actor, preset.ID, "terbitkan")
	if err != nil || published.Status != "published" || published.PublishedAt == nil {
		t.Fatalf("publish preset: %+v err=%v", published, err)
	}
	pubSvc := catalog.NewService(pool)
	pubList, err := pubSvc.ListPublished(ctx, "")
	if err != nil || len(pubList) < 1 {
		t.Fatalf("list katalog publik: %+v err=%v", pubList, err)
	}
	if _, err := pubSvc.GetPublished(ctx, preset.ID); err != nil {
		t.Fatalf("get katalog publik: %v", err)
	}
	archived, err := svc.ArchivePreset(ctx, actor, preset.ID, "arsipkan")
	if err != nil || archived.Status != "archived" || archived.ArchivedAt == nil {
		t.Fatalf("archive preset: %+v err=%v", archived, err)
	}
	if _, err := pubSvc.GetPublished(ctx, preset.ID); err == nil {
		t.Fatal("preset arsip tidak boleh tampil publik")
	}
	if err := svc.Logout(ctx, refreshed.SessionID, refreshed.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Authenticate(ctx, refreshed.User.ID, refreshed.SessionID); err == nil {
		t.Fatal("sesi setelah logout harus tidak aktif")
	}
	cleanupPreset(t, ctx, pool, preset.ID)
}

func decimalFromString(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	if err != nil {
		t.Fatalf("decimal: %v", err)
	}
	return d
}

func rawJSON(t *testing.T, v any) *json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	raw := json.RawMessage(b)
	return &raw
}

func cleanupPreset(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id string) {
	t.Helper()
	_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE entity_id = $1`, id)
	_, _ = pool.Exec(ctx, `DELETE FROM catalog_presets WHERE id = $1`, id)
}
