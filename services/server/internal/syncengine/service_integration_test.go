package syncengine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
)

func mustPayload(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return b
}

func mutation(t *testing.T, id, entity, op, entityID string, baseRev *int, payload any) Mutation {
	t.Helper()
	return Mutation{ID: id, Entity: entity, Op: op, EntityID: entityID, BaseRev: baseRev,
		Payload: mustPayload(t, payload)}
}

func intPtr(v int) *int { return &v }

func TestSyncIntegration(t *testing.T) {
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
	suffix := time.Now().UnixNano()
	reg1, err := authSvc.Register(ctx, "Sync Satu", fmt.Sprintf("sync1-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register 1: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, reg1.User.ID)
	reg2, err := authSvc.Register(ctx, "Sync Dua", fmt.Sprintf("sync2-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register 2: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, reg2.User.ID)

	svc := NewService(pool)
	pull, err := svc.Pull(ctx, reg1.User.ID, 0, 200)
	if err != nil || len(pull.Changes) != 0 || pull.NextSeq != 0 {
		t.Fatalf("pull awal: %+v err=%v", pull, err)
	}

	patientID := domain.NewID()
	noteID := domain.NewID()
	medID := domain.NewID()
	timeID := uuid.NewString()
	patientMutation := mutation(t, "m-"+domain.NewID(), "patient", "upsert", patientID, intPtr(0), map[string]any{
		"display_name": "Anak", "birth_date": "2015-05-17", "sex": "male",
		"relation": "child", "timezone": "Asia/Jakarta", "is_self": false,
	})
	schedule := domain.Schedule{
		Pattern: domain.PatternDaily, ScheduleTimezone: "Asia/Jakarta", ToleranceMinutes: 60,
		StartTime: "07:00", TimesPerDay: 1,
		Times: []domain.TimeSpec{{ID: timeID, Hour: 7, Minute: 0, Label: domain.LabelMorning, Weekdays: 127}},
	}
	medMutation := mutation(t, "m-"+domain.NewID(), "medication", "upsert", medID, intPtr(0), map[string]any{
		"patient_id": patientID, "name": "Amoxicillin", "dose_value": 500, "dose_unit": "mg",
		"start_date": "2026-12-25", "start_time": "07:00", "schedule": schedule,
	})
	noteMutation := mutation(t, "m-"+domain.NewID(), "patient_note", "upsert", noteID, intPtr(0), map[string]any{
		"patient_id": patientID, "note_date": "2026-12-25", "kind": "symptom", "text": "Batuk",
	})
	res, err := svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{patientMutation, noteMutation, medMutation}})
	if err != nil {
		t.Fatalf("push batch: %v", err)
	}
	for i, r := range res.Results {
		if r.Status != "applied" || r.Seq == nil {
			t.Fatalf("batch[%d] bukan applied: %+v", i, r)
		}
	}
	if *res.Results[0].Seq != 1 || *res.Results[2].Seq != 3 {
		t.Fatalf("urutan seq batch salah: %+v", res.Results)
	}

	logPayload := map[string]any{
		"patient_id": patientID, "medication_id": medID, "schedule_time_id": timeID,
		"slot_date": "2026-12-25", "scheduled_hour": 7, "scheduled_minute": 0,
		"scheduled_tz": "Asia/Jakarta", "scheduled_at": "2026-12-25T07:00:00+07:00",
		"status": "taken", "taken_at": "2026-12-25T07:05:00+07:00",
	}
	log1 := domain.NewID()
	res, err = svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{
		mutation(t, "m-"+domain.NewID(), "medication_log", "append", log1, nil, logPayload)}})
	if err != nil || res.Results[0].Status != "applied" || *res.Results[0].Seq != 4 {
		t.Fatalf("log append: %+v err=%v", res, err)
	}
	log2 := domain.NewID()
	res, _ = svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{
		mutation(t, "m-"+domain.NewID(), "medication_log", "append", log2, nil, logPayload)}})
	if res.Results[0].Status != "duplicate" || res.Results[0].Seq != nil {
		t.Fatalf("log duplicate: %+v", res.Results[0])
	}

	log3 := domain.NewID()
	sup := map[string]any{}
	for k, v := range logPayload {
		sup[k] = v
	}
	sup["status"] = "late"
	sup["taken_at"] = "2026-12-25T08:30:00+07:00"
	sup["supersedes_id"] = log1
	res, _ = svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{
		mutation(t, "m-"+domain.NewID(), "medication_log", "supersede", log3, nil, sup)}})
	if res.Results[0].Status != "applied" || *res.Results[0].Seq != 6 {
		t.Fatalf("supersede: %+v", res.Results[0])
	}

	// replay mutasi pertama: hasil sama, tidak ada change baru.
	res, _ = svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{patientMutation}})
	if res.Results[0].Status != "applied" || *res.Results[0].Seq != 1 {
		t.Fatalf("replay bukan hasil lama: %+v", res.Results[0])
	}
	tail, _ := svc.Pull(ctx, reg1.User.ID, 4, 200)
	if len(tail.Changes) != 2 || tail.Changes[0].Op != "delete" || tail.Changes[1].Op != "append" ||
		tail.Changes[0].EntityID != log1 || tail.Changes[1].EntityID != log3 {
		t.Fatalf("change supersede salah: %+v", tail.Changes)
	}

	// conflict rev basi.
	res, _ = svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{
		mutation(t, "m-"+domain.NewID(), "patient", "upsert", patientID, intPtr(0), map[string]any{
			"display_name": "Basi", "relation": "child", "timezone": "Asia/Jakarta",
		})}})
	if res.Results[0].Status != "conflict" || res.Results[0].Row == nil {
		t.Fatalf("conflict patient: %+v", res.Results[0])
	}

	// stok: restock 30 lalu dosis -30 diterima, dosis -1 ditolak.
	stock := func(delta int, kind string) Result {
		r, err := svc.Push(ctx, reg1.User.ID, PushRequest{Mutations: []Mutation{
			mutation(t, "m-"+domain.NewID(), "stock_tx", "append", domain.NewID(), nil, map[string]any{
				"patient_id": patientID, "medication_id": medID, "kind": kind,
				"delta": delta, "occurred_at": "2026-12-25T09:00:00+07:00",
			})}})
		if err != nil {
			t.Fatalf("stock push: %v", err)
		}
		return r.Results[0]
	}
	if r := stock(30, "restock"); r.Status != "applied" {
		t.Fatalf("restock: %+v", r)
	}
	if r := stock(-30, "dose"); r.Status != "applied" {
		t.Fatalf("dose -30: %+v", r)
	}
	if r := stock(-1, "dose"); r.Status != "error" || r.Error == nil || r.Error.Code != "VALIDATION" {
		t.Fatalf("stok negatif harus ditolak: %+v", r)
	}

	// isolasi akun lain.
	res, _ = svc.Push(ctx, reg2.User.ID, PushRequest{Mutations: []Mutation{
		mutation(t, "m-"+domain.NewID(), "medication", "upsert", domain.NewID(), intPtr(0), map[string]any{
			"patient_id": patientID, "name": "Curian", "dose_value": 1, "dose_unit": "mg",
			"start_date": "2026-12-25", "start_time": "07:00", "schedule": schedule,
		})}})
	if res.Results[0].Status != "error" || res.Results[0].Error.Code != "FORBIDDEN" {
		t.Fatalf("isolasi akun gagal: %+v", res.Results[0])
	}
	other, _ := svc.Pull(ctx, reg2.User.ID, 0, 200)
	if len(other.Changes) != 0 {
		t.Fatalf("pull akun lain bocor: %+v", other.Changes)
	}

	// pagination dan urutan ketat.
	page1, _ := svc.Pull(ctx, reg1.User.ID, 0, 2)
	if len(page1.Changes) != 2 || page1.NextSeq != 2 || !page1.HasMore {
		t.Fatalf("pull limit 2: %+v", page1)
	}
	all, _ := svc.Pull(ctx, reg1.User.ID, 0, 500)
	for i := 1; i < len(all.Changes); i++ {
		if all.Changes[i].Seq <= all.Changes[i-1].Seq {
			t.Fatalf("seq tidak naik: %+v", all.Changes)
		}
	}
}
