// Package sync menjalankan sinkronisasi offline-first dengan server MedHabit.
package sync

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/session"
	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
)

const (
	defaultPushLimit = 100
	defaultPullLimit = 200
)

// Mutation adalah satu mutasi push.
type Mutation struct {
	ID       string          `json:"id"`
	Entity   string          `json:"entity"`
	Op       string          `json:"op"`
	EntityID string          `json:"entity_id"`
	BaseRev  int             `json:"base_rev"`
	ClientAt string          `json:"client_at"`
	Payload  json.RawMessage `json:"payload"`
}

type pushRequest struct {
	DeviceID  string     `json:"device_id"`
	Mutations []Mutation `json:"mutations"`
}

// SyncError adalah error per mutasi.
type SyncError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PushResult adalah hasil satu mutasi.
type PushResult struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Row    json.RawMessage `json:"row"`
	Seq    *int64          `json:"seq"`
	Error  *SyncError      `json:"error"`
}

type pushResponse struct {
	Results []PushResult `json:"results"`
}

// Change adalah satu baris feed pull.
type Change struct {
	Seq      int64           `json:"seq"`
	Entity   string          `json:"entity"`
	EntityID string          `json:"entity_id"`
	Op       string          `json:"op"`
	Rev      *int            `json:"rev"`
	Row      json.RawMessage `json:"row"`
}

type pullResponse struct {
	Changes []Change `json:"changes"`
	NextSeq int64    `json:"next_seq"`
	HasMore bool     `json:"has_more"`
}

// Status adalah ringkasan sync untuk UI.
type Status struct {
	Mode       string `json:"mode"`
	Connected  bool   `json:"connected"`
	UserID     string `json:"userId"`
	BaseURL    string `json:"baseUrl"`
	Cursor     int64  `json:"cursor"`
	Pending    int    `json:"pending"`
	Conflicts  int    `json:"conflicts"`
	LastPushAt string `json:"lastPushAt"`
	LastPullAt string `json:"lastPullAt"`
	LastError  string `json:"lastError"`
	UpdatedAt  string `json:"updatedAt"`
}

// Engine menjalankan push dan pull untuk satu basis data lokal.
type Engine struct {
	st   *store.Store
	sess *session.Client
	mu   sync.Mutex
	now  func() time.Time
}

// New membuat engine sinkronisasi.
func New(st *store.Store, sess *session.Client) *Engine {
	return &Engine{st: st, sess: sess, now: time.Now}
}

// SetNow dipakai test untuk mengatur waktu backoff.
func (e *Engine) SetNow(fn func() time.Time) {
	if fn != nil {
		e.now = fn
	}
}

// ConnectedUserID mengembalikan akun yang sedang terhubung.
func (e *Engine) ConnectedUserID() (string, error) {
	return e.st.ConnectedUserID()
}

// Connected menandakan perangkat sudah memiliki akun terhubung.
func (e *Engine) Connected() bool {
	id, err := e.st.ConnectedUserID()
	return err == nil && id != ""
}

// Enqueue menambahkan mutasi hanya saat mode terhubung.
func (e *Engine) Enqueue(entity, entityID, op string, baseRev int, payload any) error {
	if !e.Connected() {
		return nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return e.st.EnqueueOutbox(store.OutboxMutation{
		Entity: entity, EntityID: entityID, Op: op, BaseRev: baseRev,
		PayloadJSON: string(raw),
	})
}

func (e *Engine) enqueueRaw(entity, entityID, op string, baseRev int, raw string) error {
	return e.st.EnqueueOutbox(store.OutboxMutation{
		Entity: entity, EntityID: entityID, Op: op, BaseRev: baseRev, PayloadJSON: raw,
	})
}

// Status membaca status sync tanpa melakukan jaringan.
func (e *Engine) Status() (Status, error) {
	userID, err := e.st.ConnectedUserID()
	if err != nil {
		return Status{}, err
	}
	out := Status{Mode: "local", BaseURL: e.sess.BaseURL()}
	if userID == "" {
		return out, nil
	}
	state, err := e.st.GetSyncState(userID)
	if err != nil {
		return Status{}, err
	}
	pending, err := e.st.CountOutbox()
	if err != nil {
		return Status{}, err
	}
	conflicts, err := e.st.ListConflicts()
	if err != nil {
		return Status{}, err
	}
	out.Connected = state.Connected
	out.UserID = userID
	out.Cursor = state.Cursor
	out.Pending = pending
	out.Conflicts = len(conflicts)
	out.LastPushAt = state.LastPushAt
	out.LastPullAt = state.LastPullAt
	out.LastError = state.LastError
	out.UpdatedAt = state.UpdatedAt
	if out.Connected {
		out.Mode = "connected"
	}
	return out, nil
}

func retryableCode(code string) bool {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "", "SYNC_RETRYABLE", "INTERNAL", "RATE_LIMITED":
		return true
	default:
		return false
	}
}

func backoff(attempts int) time.Duration {
	switch {
	case attempts <= 1:
		return 5 * time.Second
	case attempts == 2:
		return time.Minute
	default:
		return 5 * time.Minute
	}
}

func (e *Engine) setLastError(userID, message string) {
	state, err := e.st.GetSyncState(userID)
	if err != nil {
		return
	}
	state.UserID = userID
	state.LastError = message
	state.Connected = true
	_ = e.st.SaveSyncState(state)
}

func (e *Engine) applyServerRow(entity string, raw json.RawMessage) error {
	if len(strings.TrimSpace(string(raw))) == 0 || string(raw) == "null" {
		return nil
	}
	tx, err := e.st.DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := applyRowTx(tx, entity, "", raw); err != nil {
		return err
	}
	return tx.Commit()
}

// Push mengirim satu batch outbox. Nilai kembali adalah jumlah mutasi selesai.
func (e *Engine) Push(ctx context.Context) (int, error) {
	userID, err := e.st.ConnectedUserID()
	if err != nil {
		return 0, err
	}
	if userID == "" {
		return 0, nil
	}
	batch, err := e.st.ListOutbox(defaultPushLimit, e.now())
	if err != nil {
		return 0, err
	}
	if len(batch) == 0 {
		return 0, nil
	}
	deviceID, err := e.sess.DeviceID()
	if err != nil {
		return 0, err
	}
	req := pushRequest{DeviceID: deviceID, Mutations: make([]Mutation, 0, len(batch))}
	for _, m := range batch {
		req.Mutations = append(req.Mutations, Mutation{
			ID: m.ID, Entity: m.Entity, Op: m.Op, EntityID: m.EntityID,
			BaseRev: m.BaseRev, ClientAt: m.ClientAt, Payload: json.RawMessage(m.PayloadJSON),
		})
	}
	var res pushResponse
	if err := e.sess.Do(ctx, http.MethodPost, "/api/v1/sync/push", req, &res); err != nil {
		e.setLastError(userID, err.Error())
		return 0, err
	}
	byID := make(map[string]PushResult, len(res.Results))
	for _, r := range res.Results {
		byID[r.ID] = r
	}
	done := 0
	var firstErr string
	for _, m := range batch {
		r, ok := byID[m.ID]
		if !ok {
			_ = e.st.MarkOutboxAttempt(m.ID, m.Attempts+1, e.now().Add(backoff(m.Attempts+1)))
			firstErr = "server tidak mengembalikan hasil untuk sebagian mutasi"
			continue
		}
		switch r.Status {
		case "applied", "duplicate", "conflict":
			if err := e.applyServerRow(m.Entity, r.Row); err != nil {
				firstErr = err.Error()
				_ = e.st.MarkOutboxAttempt(m.ID, m.Attempts+1, e.now().Add(backoff(m.Attempts+1)))
				continue
			}
			if r.Status == "conflict" || r.Status == "duplicate" {
				msg := "Perubahan diganti versi server."
				if r.Status == "duplicate" {
					msg = "Data sudah ada di server."
				}
				if r.Error != nil && strings.TrimSpace(r.Error.Message) != "" {
					msg = r.Error.Message
				}
				_ = e.st.AddConflict(store.Conflict{
					MutationID: m.ID, Entity: m.Entity, EntityID: m.EntityID,
					ServerRowJSON: string(r.Row), Message: msg,
				})
			}
			if err := e.st.DeleteOutbox(m.ID); err != nil {
				return done, err
			}
			done++
		case "error":
			code := ""
			msg := "mutasi ditolak server"
			if r.Error != nil {
				code = r.Error.Code
				if strings.TrimSpace(r.Error.Message) != "" {
					msg = r.Error.Message
				}
			}
			if retryableCode(code) {
				_ = e.st.MarkOutboxAttempt(m.ID, m.Attempts+1, e.now().Add(backoff(m.Attempts+1)))
				firstErr = msg
				continue
			}
			_ = e.st.AddConflict(store.Conflict{
				MutationID: m.ID, Entity: m.Entity, EntityID: m.EntityID,
				Message: msg,
			})
			_ = e.st.DeleteOutbox(m.ID)
			done++
		default:
			_ = e.st.MarkOutboxAttempt(m.ID, m.Attempts+1, e.now().Add(backoff(m.Attempts+1)))
			firstErr = "status mutasi tidak dikenal"
		}
	}
	state, err := e.st.GetSyncState(userID)
	if err == nil {
		state.Connected = true
		state.LastPushAt = e.now().UTC().Format(time.RFC3339Nano)
		if firstErr != "" {
			state.LastError = firstErr
		} else {
			state.LastError = ""
		}
		_ = e.st.SaveSyncState(state)
	}
	return done, nil
}

// Pull menarik semua perubahan sejak cursor sampai habis.
func (e *Engine) Pull(ctx context.Context) error {
	userID, err := e.st.ConnectedUserID()
	if err != nil {
		return err
	}
	if userID == "" {
		return nil
	}
	state, err := e.st.GetSyncState(userID)
	if err != nil {
		return err
	}
	for page := 0; page < 50; page++ {
		var res pullResponse
		path := fmt.Sprintf("/api/v1/sync/pull?since=%d&limit=%d", state.Cursor, defaultPullLimit)
		if err := e.sess.Do(ctx, http.MethodGet, path, nil, &res); err != nil {
			e.setLastError(userID, err.Error())
			return err
		}
		if len(res.Changes) == 0 && !res.HasMore {
			state.LastPullAt = e.now().UTC().Format(time.RFC3339Nano)
			state.LastError = ""
			state.Connected = true
			_ = e.st.SaveSyncState(state)
			return nil
		}
		tx, err := e.st.DB().Begin()
		if err != nil {
			return err
		}
		var conflicts []store.Conflict
		applyErr := error(nil)
		for _, ch := range res.Changes {
			var pendingID string
			err := tx.QueryRow(`SELECT id FROM sync_outbox WHERE entity = ? AND entity_id = ?
				ORDER BY rowid LIMIT 1`, ch.Entity, ch.EntityID).Scan(&pendingID)
			if err == nil && pendingID != "" {
				if _, err := tx.Exec(`DELETE FROM sync_outbox WHERE id = ?`, pendingID); err != nil {
					applyErr = err
					break
				}
				if ch.Entity != "medication_log" && ch.Entity != "stock_tx" && ch.Entity != "dose_event" {
					conflicts = append(conflicts, store.Conflict{
						Entity: ch.Entity, EntityID: ch.EntityID, ServerRowJSON: string(ch.Row),
						Message: "Perubahan diganti versi server.",
					})
				}
			} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
				applyErr = err
				break
			}
			if err := applyRowTx(tx, ch.Entity, ch.EntityID, ch.Row); err != nil {
				applyErr = err
				break
			}
		}
		if applyErr != nil {
			_ = tx.Rollback()
			e.setLastError(userID, applyErr.Error())
			return applyErr
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		for _, c := range conflicts {
			_ = e.st.AddConflict(c)
		}
		state.Cursor = res.NextSeq
		state.LastPullAt = e.now().UTC().Format(time.RFC3339Nano)
		state.LastError = ""
		state.Connected = true
		if err := e.st.SaveSyncState(state); err != nil {
			return err
		}
		if !res.HasMore {
			return nil
		}
	}
	return nil
}

// SyncNow menjalankan push berulang lalu pull sampai cursor terbaru.
func (e *Engine) SyncNow(ctx context.Context) (Status, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.Connected() {
		err := errors.New("belum terhubung ke akun")
		st, _ := e.Status()
		return st, err
	}
	var firstErr error
	for batch := 0; batch < 50; batch++ {
		done, err := e.Push(ctx)
		if err != nil {
			firstErr = err
			break
		}
		if done == 0 {
			break
		}
	}
	if err := e.Pull(ctx); err != nil && firstErr == nil {
		firstErr = err
	}
	st, statusErr := e.Status()
	if statusErr != nil {
		return Status{}, statusErr
	}
	return st, firstErr
}

type serverPatient struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"display_name"`
	BirthDate   *string `json:"birth_date"`
	Sex         *string `json:"sex"`
	Relation    string  `json:"relation"`
	IsSelf      bool    `json:"is_self"`
	Timezone    string  `json:"timezone"`
	Rev         int     `json:"rev"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

func serverStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func patientFromStore(p store.Patient) serverPatient {
	birth := p.BirthDate
	sex := p.Sex
	return serverPatient{
		ID: p.ID, DisplayName: p.DisplayName, BirthDate: &birth, Sex: &sex,
		Relation: p.Relation, IsSelf: p.IsSelf, Timezone: p.Timezone, Rev: p.Rev,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func (e *Engine) fetchServerPatients(ctx context.Context) ([]serverPatient, error) {
	var out []serverPatient
	if err := e.sess.Do(ctx, http.MethodGet, "/api/v1/patients", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Connect memetakan profil diri ke id akun, mengambil bootstrap server, dan
// memasukkan data lokal ke outbox. preferLocal dipakai saat register.
func (e *Engine) Connect(ctx context.Context, preferLocal bool) error {
	state := e.sess.State()
	if !state.Authenticated || state.UserID == "" {
		return errors.New("sesi belum masuk")
	}
	userID := state.UserID
	if current, _ := e.st.ConnectedUserID(); current != "" {
		if current == userID {
			return nil
		}
		return errors.New("keluar dari akun sebelumnya sebelum masuk ke akun lain")
	}
	me, err := e.sess.Me(ctx)
	if err != nil {
		return err
	}
	serverPatients, err := e.fetchServerPatients(ctx)
	if err != nil {
		return err
	}
	serverByID := make(map[string]serverPatient, len(serverPatients))
	var serverSelf serverPatient
	for _, p := range serverPatients {
		serverByID[p.ID] = p
		if p.ID == userID || p.IsSelf {
			serverSelf = p
		}
	}
	if serverSelf.ID == "" {
		return errors.New("profil diri server tidak ditemukan")
	}

	localPatients, err := e.st.ListPatients()
	if err != nil {
		return err
	}
	var localSelf store.Patient
	for _, p := range localPatients {
		if p.IsSelf {
			localSelf = p
			break
		}
	}
	localSettings, err := e.st.GetSettings()
	if err != nil {
		return err
	}

	chosen := serverPatient{
		ID: userID, DisplayName: serverSelf.DisplayName, BirthDate: serverSelf.BirthDate,
		Sex: serverSelf.Sex, Relation: "self", IsSelf: true, Timezone: serverSelf.Timezone,
		Rev: serverSelf.Rev, CreatedAt: serverSelf.CreatedAt, UpdatedAt: serverSelf.UpdatedAt,
	}
	if preferLocal && localSelf.ID != "" {
		chosen.DisplayName = localSelf.DisplayName
		if localSelf.BirthDate != "" {
			b := localSelf.BirthDate
			chosen.BirthDate = &b
		}
		if localSelf.Sex != "" {
			s := localSelf.Sex
			chosen.Sex = &s
		}
		chosen.Timezone = localSelf.Timezone
		chosen.CreatedAt = localSelf.CreatedAt
	}
	if chosen.DisplayName == "" {
		chosen.DisplayName = "Saya"
	}
	if chosen.Timezone == "" {
		chosen.Timezone = localSettings.Timezone
	}
	if chosen.Timezone == "" {
		chosen.Timezone = "Asia/Jakarta"
	}

	tx, err := e.st.DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`PRAGMA defer_foreign_keys = ON`); err != nil {
		return err
	}
	now := store.Now()
	created := chosen.CreatedAt
	if created == "" {
		created = now
	}
	updated := chosen.UpdatedAt
	if updated == "" {
		updated = now
	}
	if _, err := tx.Exec(`INSERT INTO patients
		(id, display_name, birth_date, sex, relation, is_self, timezone, rev, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, 'self', 1, ?, ?, ?, ?, NULL)
		ON CONFLICT(id) DO UPDATE SET display_name = excluded.display_name,
			birth_date = excluded.birth_date, sex = excluded.sex, relation = 'self',
			is_self = 1, timezone = excluded.timezone, rev = excluded.rev,
			updated_at = excluded.updated_at, deleted_at = NULL`,
		userID, chosen.DisplayName, serverStr(chosen.BirthDate), serverStr(chosen.Sex),
		chosen.Timezone, chosen.Rev, created, updated); err != nil {
		return err
	}
	if localSelf.ID != "" && localSelf.ID != userID {
		for _, table := range []string{"medications", "medication_logs", "stock_transactions", "patient_notes"} {
			if _, err := tx.Exec(`UPDATE `+table+` SET patient_id = ? WHERE patient_id = ?`, userID, localSelf.ID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE settings SET active_patient_id = ? WHERE active_patient_id = ?`, userID, localSelf.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM patients WHERE id = ?`, localSelf.ID); err != nil {
			return err
		}
	}

	var localSelfID string
	if err := tx.QueryRow(`SELECT id FROM patients WHERE is_self = 1 AND deleted_at IS NULL LIMIT 1`).Scan(&localSelfID); err != nil {
		return err
	}
	_ = localSelfID

	settingsID := ""
	_ = tx.QueryRow(`SELECT id FROM settings LIMIT 1`).Scan(&settingsID)
	if settingsID != "" && settingsID != userID {
		if _, err := tx.Exec(`DELETE FROM settings WHERE id = ?`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE settings SET id = ? WHERE id = ?`, userID, settingsID); err != nil {
			return err
		}
	}
	if settingsID == "" {
		if _, err := tx.Exec(`INSERT INTO settings (id, timezone, onboarded, updated_at) VALUES (?, ?, 1, ?)`,
			userID, chosen.Timezone, now); err != nil {
			return err
		}
	}
	if preferLocal {
		if _, err := tx.Exec(`UPDATE settings SET rev = ?, onboarded = 1, updated_at = ? WHERE id = ?`,
			me.Settings.Rev, now, userID); err != nil {
			return err
		}
	} else {
		snooze := "[5,10,30]"
		if len(me.Settings.SnoozeMinutes) > 0 {
			snooze = string(me.Settings.SnoozeMinutes)
		}
		quietStart := localSettings.QuietStart
		quietEnd := localSettings.QuietEnd
		if me.Settings.QuietStart != nil {
			quietStart = clockVal(*me.Settings.QuietStart)
		}
		if me.Settings.QuietEnd != nil {
			quietEnd = clockVal(*me.Settings.QuietEnd)
		}
		if _, err := tx.Exec(`UPDATE settings SET timezone = ?, quiet_start = ?, quiet_end = ?,
			advance_minutes = ?, snooze_minutes = ?, refill_reminder = ?, rev = ?, onboarded = 1, updated_at = ?
			WHERE id = ?`,
			defaultStr(me.Settings.Timezone, chosen.Timezone), quietStart, quietEnd,
			me.Settings.AdvanceMinutes, snooze, boolInt(me.Settings.RefillReminder),
			me.Settings.Rev, now, userID); err != nil {
			return err
		}
	}

	for _, p := range serverPatients {
		if p.ID == userID || p.IsSelf {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT count(*) FROM patients WHERE id = ?`, p.ID).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 && preferLocal {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO patients
			(id, display_name, birth_date, sex, relation, is_self, timezone, rev, created_at, updated_at, deleted_at)
			VALUES (?, ?, ?, ?, ?, 0, ?, ?, ?, ?, NULL)
			ON CONFLICT(id) DO UPDATE SET display_name = excluded.display_name,
				birth_date = excluded.birth_date, sex = excluded.sex, relation = excluded.relation,
				timezone = excluded.timezone, rev = excluded.rev, updated_at = excluded.updated_at`,
			p.ID, p.DisplayName, serverStr(p.BirthDate), serverStr(p.Sex),
			defaultStr(p.Relation, "other"), defaultStr(p.Timezone, "Asia/Jakarta"),
			p.Rev, defaultStr(p.CreatedAt, now), defaultStr(p.UpdatedAt, now)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// Enqueue lokal setelah remap. Urutan parent sebelum child.
	localPatients, err = e.st.ListPatients()
	if err != nil {
		return err
	}
	for _, p := range localPatients {
		if p.IsSelf {
			base := serverSelf.Rev
			if !preferLocal {
				continue
			}
			raw, err := json.Marshal(PatientPayload(p))
			if err != nil {
				return err
			}
			if err := e.enqueueRaw("patient", p.ID, "upsert", base, string(raw)); err != nil {
				return err
			}
			continue
		}
		base := 0
		if sp, ok := serverByID[p.ID]; ok {
			if !preferLocal {
				continue
			}
			base = sp.Rev
		}
		raw, err := json.Marshal(PatientPayload(p))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("patient", p.ID, "upsert", base, string(raw)); err != nil {
			return err
		}
	}

	meds, err := e.st.ListAllMedications()
	if err != nil {
		return err
	}
	for _, m := range meds {
		raw, err := json.Marshal(MedicationPayload(m))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("medication", m.ID, "upsert", 0, string(raw)); err != nil {
			return err
		}
	}
	logs, err := e.st.ListAllLogs()
	if err != nil {
		return err
	}
	for _, l := range logs {
		raw, err := json.Marshal(LogPayload(l))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("medication_log", l.ID, "append", 0, string(raw)); err != nil {
			return err
		}
	}
	stocks, err := e.st.ListAllStockTransactions()
	if err != nil {
		return err
	}
	for _, t := range stocks {
		raw, err := json.Marshal(StockPayload(t))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("stock_tx", t.ID, "append", 0, string(raw)); err != nil {
			return err
		}
	}
	notes, err := e.st.ListAllNotes()
	if err != nil {
		return err
	}
	for _, n := range notes {
		raw, err := json.Marshal(NotePayload(n))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("patient_note", n.ID, "upsert", 0, string(raw)); err != nil {
			return err
		}
	}
	if preferLocal {
		settings, err := e.st.GetSettings()
		if err != nil {
			return err
		}
		raw, err := json.Marshal(SettingsPayload(settings))
		if err != nil {
			return err
		}
		if err := e.enqueueRaw("settings", userID, "upsert", me.Settings.Rev, string(raw)); err != nil {
			return err
		}
	}

	stateRow, err := e.st.GetSyncState(userID)
	if err != nil {
		return err
	}
	stateRow.UserID = userID
	stateRow.Connected = true
	stateRow.LastError = ""
	if stateRow.Cursor == 0 && !preferLocal {
		stateRow.Cursor = 0
	}
	if err := e.st.SaveSyncState(stateRow); err != nil {
		return err
	}
	return nil
}
