package care

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

func int64Ptr(v int) *int { return &v }

func TestCareIntegration(t *testing.T) {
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
	authSvc := auth.NewService(pool, strings.Repeat("c", 32))
	suffix := time.Now().UnixNano()
	owner, err := authSvc.Register(ctx, "Owner", fmt.Sprintf("care-owner-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register owner: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, owner.User.ID)
	caregiver, err := authSvc.Register(ctx, "Caregiver", fmt.Sprintf("care-giver-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register caregiver: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, caregiver.User.ID)
	other, err := authSvc.Register(ctx, "Other", fmt.Sprintf("care-other-%d@example.com", suffix), "rahasia123")
	if err != nil {
		t.Fatalf("register other: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, other.User.ID)

	var patientID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM patients
		WHERE account_id = $1 AND is_self AND deleted_at IS NULL`, owner.User.ID).Scan(&patientID); err != nil {
		t.Fatalf("patient self: %v", err)
	}
	svc := NewService(pool)
	syncSvc := syncengine.NewService(pool)
	medID := domain.NewID()
	timeID := uuid.NewString()
	sched := domain.Schedule{Pattern: domain.PatternDaily, ScheduleTimezone: "Asia/Jakarta",
		ToleranceMinutes: 30, TimesPerDay: 1,
		Times: []domain.TimeSpec{{ID: timeID, Hour: 8, Minute: 0, Label: domain.LabelMorning, SortOrder: 1}}}
	medPayload, _ := json.Marshal(map[string]any{
		"patient_id": patientID, "name": "Obat Care", "dose_value": "1", "dose_unit": "tablet",
		"start_date": "2026-12-01", "start_time": "08:00", "notes": "rahasia-obat",
		"notes_reminder": "rahasia-pengingat", "schedule": sched,
	})
	base0 := 0
	push, err := syncSvc.Push(ctx, owner.User.ID, syncengine.PushRequest{Mutations: []syncengine.Mutation{{
		ID: domain.NewID(), Entity: "medication", Op: "upsert", EntityID: medID,
		BaseRev: &base0, Payload: medPayload,
	}}})
	if err != nil || len(push.Results) != 1 || push.Results[0].Status != "applied" {
		t.Fatalf("push medication: %+v err=%v", push, err)
	}

	inv, err := svc.CreateInvite(ctx, owner.User.ID, InviteInput{
		PatientID: patientID, Email: caregiver.User.Email, Relation: "child", Role: "helper"})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	if len(inv.Code) != 8 {
		t.Fatalf("kode undangan harus 8 karakter: %q", inv.Code)
	}
	incoming, err := svc.ListInvites(ctx, caregiver.User.ID)
	if err != nil || len(incoming.Incoming) != 1 {
		t.Fatalf("list invites incoming: %+v err=%v", incoming, err)
	}
	link, err := svc.AcceptInvite(ctx, caregiver.User.ID, inv.Code)
	if err != nil || link.Status != "accepted" {
		t.Fatalf("accept invite: %+v err=%v", link, err)
	}
	patients, err := svc.ListPatients(ctx, caregiver.User.ID)
	if err != nil {
		t.Fatalf("list patients caregiver: %v", err)
	}
	foundPatient := false
	for _, ps := range patients {
		if ps.Patient.ID == patientID {
			foundPatient = true
		}
	}
	if !foundPatient {
		t.Fatalf("list patients caregiver tidak memuat pasien tertaut: %+v", patients)
	}
	meds, err := svc.Medications(ctx, caregiver.User.ID, patientID)
	if err != nil || len(meds) != 1 {
		t.Fatalf("medications caregiver: %+v err=%v", meds, err)
	}
	if strings.Contains(string(meds[0]), "rahasia") || strings.Contains(string(meds[0]), `"notes"`) {
		t.Fatalf("catatan pribadi bocor: %s", string(meds[0]))
	}
	if _, err := svc.PatientOverview(ctx, other.User.ID, patientID, "7d"); err == nil {
		t.Fatal("non-caregiver harus 404")
	} else if ae, ok := apperr.As(err); !ok || ae.Status != 404 {
		t.Fatalf("non-caregiver harus 404: %v", err)
	}

	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format(domain.DateLayout)
	hour := 8
	logRow, err := svc.CreateLog(ctx, caregiver.User.ID, patientID, LogInput{
		MedicationID: medID, SlotDate: today, Hour: &hour, Status: "taken"})
	if err != nil {
		t.Fatalf("create care log: %v", err)
	}
	if !strings.Contains(string(logRow), "caregiver") {
		t.Fatalf("log harus source caregiver: %s", string(logRow))
	}
	pull, err := syncSvc.Pull(ctx, owner.User.ID, 0, 200)
	if err != nil {
		t.Fatalf("pull owner: %v", err)
	}
	foundLog := false
	for _, ch := range pull.Changes {
		if ch.Entity == "medication_log" {
			foundLog = true
		}
	}
	if !foundLog {
		t.Fatalf("perubahan log caregiver harus masuk feed owner: %+v", pull.Changes)
	}

	noteRow, err := svc.CreateNote(ctx, caregiver.User.ID, patientID, NoteInput{
		NoteDate: today, Kind: "symptom", Text: "Pusing ringan"})
	if err != nil {
		t.Fatalf("create care note: %v", err)
	}
	var note struct {
		ID  string `json:"id"`
		Rev int    `json:"rev"`
	}
	_ = json.Unmarshal(noteRow, &note)
	text := "Pusing berkurang"
	patched, err := svc.UpdateNote(ctx, caregiver.User.ID, patientID, note.ID, NotePatch{
		Text: &text, BaseRev: &note.Rev})
	if err != nil || !strings.Contains(string(patched), `"rev":2`) && !strings.Contains(string(patched), `"rev": 2`) {
		t.Fatalf("patch note: %s err=%v", string(patched), err)
	}

	rep, err := svc.ReportData(ctx, caregiver.User.ID, patientID, "", "", true)
	if err != nil {
		t.Fatalf("report-data: %v", err)
	}
	if rep.Privacy.IncludesPrivateMedNotes || len(rep.Notes) != 1 {
		t.Fatalf("privasi laporan salah: %+v notes=%d", rep.Privacy, len(rep.Notes))
	}
	for _, m := range rep.Medications {
		if m.PrivateNoteIncluded || m.PrivateNote != "" {
			t.Fatalf("private note masuk laporan: %+v", m)
		}
	}

	if _, err := svc.UpdateLinkRole(ctx, owner.User.ID, link.ID, "viewer"); err != nil {
		t.Fatalf("update role viewer: %v", err)
	}
	if _, err := svc.CreateLog(ctx, caregiver.User.ID, patientID, LogInput{
		MedicationID: medID, SlotDate: today, Hour: &hour, Status: "taken"}); err == nil {
		t.Fatal("viewer seharusnya 403 saat menulis")
	} else if ae, ok := apperr.As(err); !ok || ae.Status != 403 {
		t.Fatalf("viewer harus 403: %v", err)
	}
	if _, err := svc.UpdateLinkRole(ctx, owner.User.ID, link.ID, "manager"); err != nil {
		t.Fatalf("update role manager: %v", err)
	}
	stockRow, err := svc.AddStock(ctx, caregiver.User.ID, patientID, StockInput{
		MedicationID: medID, Kind: "restock", Delta: decimalFromInt(20), Reason: "beli"})
	if err != nil || !strings.Contains(string(stockRow), "caregiver") {
		t.Fatalf("stock caregiver: %s err=%v", string(stockRow), err)
	}

	if err := svc.RevokeLink(ctx, owner.User.ID, link.ID); err != nil {
		t.Fatalf("revoke link: %v", err)
	}
	if _, err := svc.PatientOverview(ctx, caregiver.User.ID, patientID, "7d"); err == nil {
		t.Fatal("setelah revoke harus 404")
	}
}

func decimalFromInt(n int) decimal.Decimal {
	return decimal.NewFromInt(int64(n))
}
