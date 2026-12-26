package patients

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

func TestRestWritesReachChangeFeed(t *testing.T) {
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

	authSvc := auth.NewService(pool, strings.Repeat("s", 32))
	reg, err := authSvc.Register(ctx, "Feed Test", fmt.Sprintf("feed-%d@example.com", time.Now().UnixNano()), "rahasia123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, reg.User.ID)

	syncSvc := syncengine.NewService(pool)
	pull, err := syncSvc.Pull(ctx, reg.User.ID, 0, 200)
	if err != nil {
		t.Fatalf("pull bootstrap: %v", err)
	}
	if len(pull.Changes) != 2 {
		t.Fatalf("bootstrap harus 2 perubahan, dapat %d", len(pull.Changes))
	}
	entities := map[string]bool{}
	for _, c := range pull.Changes {
		entities[c.Entity] = true
	}
	if !entities["patient"] || !entities["settings"] {
		t.Fatalf("bootstrap tidak lengkap: %+v", pull.Changes)
	}

	svc := NewService(pool)
	child, err := svc.Create(ctx, reg.User.ID, CreateInput{DisplayName: "Anak", Relation: "child"})
	if err != nil {
		t.Fatalf("create patient: %v", err)
	}
	note, err := svc.CreateNote(ctx, reg.User.ID, child.ID, NoteInput{NoteDate: "2026-12-26", Kind: "symptom", Text: "Batuk"})
	if err != nil {
		t.Fatalf("create note: %v", err)
	}
	text := "Batuk malam"
	updatedNote, err := svc.UpdateNote(ctx, reg.User.ID, child.ID, note.ID, NoteUpdate{Text: &text, BaseRev: note.Rev})
	if err != nil {
		t.Fatalf("update note: %v", err)
	}
	if updatedNote.Rev != note.Rev+1 {
		t.Fatalf("rev catatan tidak naik: %d -> %d", note.Rev, updatedNote.Rev)
	}
	if err := svc.DeleteNote(ctx, reg.User.ID, child.ID, note.ID, updatedNote.Rev); err != nil {
		t.Fatalf("delete note: %v", err)
	}
	name := "Anak Baru"
	if _, err := svc.Update(ctx, reg.User.ID, child.ID, UpdateInput{DisplayName: &name}); err != nil {
		t.Fatalf("update patient: %v", err)
	}
	if err := svc.Archive(ctx, reg.User.ID, child.ID); err != nil {
		t.Fatalf("archive patient: %v", err)
	}
	tz := "Asia/Makassar"
	if _, err := authSvc.UpdateMe(ctx, reg.User.ID, auth.UpdateMeInput{Timezone: &tz}); err != nil {
		t.Fatalf("update me: %v", err)
	}

	pull, err = syncSvc.Pull(ctx, reg.User.ID, pull.NextSeq, 200)
	if err != nil {
		t.Fatalf("pull lanjutan: %v", err)
	}
	want := []struct {
		entity string
		op     string
	}{
		{"patient", "upsert"},
		{"patient_note", "upsert"},
		{"patient_note", "upsert"},
		{"patient_note", "delete"},
		{"patient", "upsert"},
		{"patient", "delete"},
		{"patient", "upsert"},
		{"settings", "upsert"},
	}
	if len(pull.Changes) != len(want) {
		t.Fatalf("jumlah perubahan %d, mau %d: %+v", len(pull.Changes), len(want), pull.Changes)
	}
	for i, w := range want {
		got := pull.Changes[i]
		if got.Entity != w.entity || got.Op != w.op {
			t.Fatalf("change[%d] = %s/%s, mau %s/%s", i, got.Entity, got.Op, w.entity, w.op)
		}
		var row map[string]any
		if err := json.Unmarshal(got.Row, &row); err != nil {
			t.Fatalf("row change[%d] bukan JSON: %v", i, err)
		}
		if _, ok := row["rev"]; !ok {
			t.Fatalf("row change[%d] tanpa rev: %s", i, got.Row)
		}
	}
}
