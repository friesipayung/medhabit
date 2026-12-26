package syncengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
)

const maxPushMutations = 100
const defaultPullLimit = 200
const maxPullLimit = 500

// Service menjalankan push/pull sinkronisasi.
type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

var allowedEntities = map[string]bool{
	"patient": true, "patient_note": true, "medication": true, "medication_log": true,
	"dose_event": true, "stock_tx": true, "catalog_item": true, "settings": true,
}

var entityOps = map[string]map[string]bool{
	"patient":        {"upsert": true, "delete": true},
	"patient_note":   {"upsert": true, "delete": true},
	"medication":     {"upsert": true, "delete": true},
	"medication_log": {"append": true, "supersede": true},
	"dose_event":     {"append": true},
	"stock_tx":       {"append": true},
	"catalog_item":   {"upsert": true, "delete": true},
	"settings":       {"upsert": true},
}

func (s *Service) Push(ctx context.Context, userID string, req PushRequest) (PushResponse, error) {
	if len(req.Mutations) == 0 {
		return PushResponse{}, apperr.Validation("mutations wajib berisi minimal satu item")
	}
	if len(req.Mutations) > maxPushMutations {
		return PushResponse{}, apperr.Validation("maksimal 100 mutasi per request")
	}
	var deviceID *string
	if req.DeviceID != nil && strings.TrimSpace(*req.DeviceID) != "" {
		v := strings.TrimSpace(*req.DeviceID)
		if _, err := uuid.Parse(v); err != nil {
			return PushResponse{}, apperr.Validation("device_id harus UUID")
		}
		deviceID = &v
	}
	for i, m := range req.Mutations {
		if strings.TrimSpace(m.ID) == "" {
			return PushResponse{}, apperr.Validation(fmt.Sprintf("mutations[%d].id wajib diisi", i))
		}
		if _, err := uuid.Parse(strings.TrimSpace(m.EntityID)); err != nil {
			return PushResponse{}, apperr.Validation(fmt.Sprintf("mutations[%d].entity_id harus UUID", i))
		}
		if m.Entity == "" || m.Op == "" {
			return PushResponse{}, apperr.Validation(fmt.Sprintf("mutations[%d] entity/op wajib diisi", i))
		}
		if m.ClientAt != "" {
			if _, err := time.Parse(time.RFC3339, m.ClientAt); err != nil {
				return PushResponse{}, apperr.Validation(fmt.Sprintf("mutations[%d].client_at harus RFC3339", i))
			}
		}
	}

	out := PushResponse{Results: make([]Result, 0, len(req.Mutations))}
	for _, m := range req.Mutations {
		res := s.applyWithIdempotency(ctx, userID, deviceID, m)
		out.Results = append(out.Results, res)
	}
	return out, nil
}

func mutationStorageID(userID, mutationID string) string {
	if _, err := uuid.Parse(mutationID); err == nil {
		return mutationID
	}
	return domain.DeterministicID("sync-mutation|" + userID + "|" + mutationID)
}

// applyWithIdempotency membungkus satu mutasi dalam transaksi dan menyimpan
// hasilnya agar replay tidak menerapkan ulang.
func (s *Service) applyWithIdempotency(ctx context.Context, userID string, deviceID *string, m Mutation) Result {
	storageID := mutationStorageID(userID, m.ID)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		s.logError("begin", err)
		return errorResult(m.ID, "SYNC_RETRYABLE", "database sibuk")
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `INSERT INTO sync_mutations (id, user_id, device_id, result)
		VALUES ($1, $2, $3, '{}'::jsonb) ON CONFLICT (id) DO NOTHING`, storageID, userID, deviceID)
	if err != nil {
		s.logError("insert mutation", err)
		return errorResult(m.ID, "SYNC_RETRYABLE", "database sibuk")
	}
	if tag.RowsAffected() == 0 {
		// Mutasi sudah pernah diproses (mungkin oleh request paralel).
		var owner, stored string
		err := s.pool.QueryRow(ctx, `SELECT user_id::text, result::text FROM sync_mutations WHERE id = $1`, storageID).
			Scan(&owner, &stored)
		if err != nil {
			s.logError("read replay", err)
			return errorResult(m.ID, "SYNC_RETRYABLE", "database sibuk")
		}
		if owner != userID {
			return errorResult(m.ID, "VALIDATION", "mutation_id sudah dipakai akun lain")
		}
		var res Result
		if json.Unmarshal([]byte(stored), &res) == nil && res.ID != "" {
			return res
		}
		return errorResult(m.ID, "SYNC_RETRYABLE", "hasil mutasi tidak terbaca")
	}

	res := s.applyMutation(ctx, tx, userID, m)
	if res.Status == "error" {
		// Rollback penuh lalu simpan hasil error (tetap idempoten).
		_ = tx.Rollback(ctx)
		s.saveFinalResult(ctx, storageID, userID, deviceID, res)
		return res
	}
	resBytes, err := json.Marshal(res)
	if err != nil {
		_ = tx.Rollback(ctx)
		return errorResult(m.ID, "SYNC_RETRYABLE", "hasil mutasi gagal disusun")
	}
	if _, err := tx.Exec(ctx, `UPDATE sync_mutations SET result = $2::jsonb WHERE id = $1`, storageID, string(resBytes)); err != nil {
		s.logError("update mutation result", err)
		_ = tx.Rollback(ctx)
		return errorResult(m.ID, "SYNC_RETRYABLE", "database sibuk")
	}
	if err := tx.Commit(ctx); err != nil {
		s.logError("commit", err)
		return errorResult(m.ID, "SYNC_RETRYABLE", "database sibuk")
	}
	return res
}

func (s *Service) saveFinalResult(ctx context.Context, storageID, userID string, deviceID *string, res Result) {
	b, err := json.Marshal(res)
	if err != nil {
		return
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO sync_mutations (id, user_id, device_id, result)
		VALUES ($1, $2, $3, $4::jsonb) ON CONFLICT (id) DO NOTHING`, storageID, userID, deviceID, string(b))
}

func (s *Service) logError(where string, err error) {
	// Biar pemanggil HTTP yang mencatat; di sini cukup membungkus pesan.
	_ = where
	_ = err
}

func errorResult(id, code, message string) Result {
	return Result{ID: id, Status: "error", Error: &SyncError{Code: code, Message: message}}
}

func (s *Service) applyMutation(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	if !allowedEntities[m.Entity] {
		return errorResult(m.ID, "VALIDATION", "entity tidak dikenal")
	}
	if !entityOps[m.Entity][m.Op] {
		return errorResult(m.ID, "VALIDATION", "op tidak valid untuk entity ini")
	}
	m.EntityID = strings.TrimSpace(m.EntityID)
	var res Result
	switch m.Entity {
	case "patient":
		res = s.applyPatient(ctx, tx, userID, m)
	case "patient_note":
		res = s.applyPatientNote(ctx, tx, userID, m)
	case "medication":
		res = s.applyMedication(ctx, tx, userID, m)
	case "medication_log":
		res = s.applyMedicationLog(ctx, tx, userID, m)
	case "dose_event":
		res = s.applyDoseEvent(ctx, tx, userID, m)
	case "stock_tx":
		res = s.applyStockTx(ctx, tx, userID, m)
	case "catalog_item":
		res = s.applyCatalogItem(ctx, tx, userID, m)
	case "settings":
		res = s.applySettings(ctx, tx, userID, m)
	default:
		return errorResult(m.ID, "VALIDATION", "entity tidak dikenal")
	}
	if res.Status == "error" {
		return res
	}
	res.ID = m.ID
	return res
}

// nextSeq mengalokasikan seq berikutnya untuk change log user.
func nextSeq(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO user_sync_state (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return 0, err
	}
	var seq int64
	err := tx.QueryRow(ctx, `UPDATE user_sync_state SET last_seq = last_seq + 1
		WHERE user_id = $1 RETURNING last_seq`, userID).Scan(&seq)
	return seq, err
}

func addChange(ctx context.Context, tx pgx.Tx, userID, entity, entityID, op string, rev *int, row json.RawMessage) (int64, error) {
	seq, err := nextSeq(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO sync_changes (user_id, seq, entity, entity_id, op, rev, row)
		VALUES ($1, $2, $3::sync_entity, $4::uuid, $5::sync_op, $6, $7::jsonb)`,
		userID, seq, entity, entityID, op, rev, string(row))
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// RecordChange mencatat perubahan ke feed sync milik user (dipakai modul care).
func RecordChange(ctx context.Context, tx pgx.Tx, userID, entity, entityID, op string, rev *int, row json.RawMessage) (int64, error) {
	return addChange(ctx, tx, userID, entity, entityID, op, rev, row)
}

// SnapshotRow mengembalikan snapshot JSON baris entity tanpa kolom internal.
func (s *Service) SnapshotRow(ctx context.Context, tx pgx.Tx, entity, id string) (json.RawMessage, error) {
	return s.fetchRow(ctx, tx, entity, id)
}

func (s *Service) fetchRow(ctx context.Context, tx pgx.Tx, entity, id string) (json.RawMessage, error) {
	var table string
	switch entity {
	case "patient":
		table = "patients"
	case "patient_note":
		table = "patient_notes"
	case "medication":
		table = "medications"
	case "medication_log":
		table = "medication_logs"
	case "dose_event":
		table = "dose_events"
	case "stock_tx":
		table = "stock_transactions"
	case "catalog_item":
		table = "catalog_items"
	case "settings":
		table = "settings"
	default:
		return nil, fmt.Errorf("unknown entity %s", entity)
	}
	var row json.RawMessage
	err := tx.QueryRow(ctx, `SELECT to_jsonb(t) - 'owner_id' - 'account_id' - 'recorded_by'
		- 'created_by' - 'updated_by' - 'received_at' FROM `+table+` t WHERE t.id = $1`, id).Scan(&row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return row, err
}

func (s *Service) conflictResult(ctx context.Context, tx pgx.Tx, mutationID, entity, id string) Result {
	row, err := s.fetchRow(ctx, tx, entity, id)
	if err != nil {
		return errorResult(mutationID, "SYNC_RETRYABLE", "gagal membaca baris terbaru")
	}
	if row == nil {
		return errorResult(mutationID, "SYNC_RETRYABLE", "data belum ada di server")
	}
	return Result{ID: mutationID, Status: "conflict", Row: row,
		Error: &SyncError{Code: "SYNC_CONFLICT", Message: "data di server lebih baru"}}
}

func (s *Service) duplicateResult(ctx context.Context, tx pgx.Tx, mutationID, entity, id string) Result {
	row, err := s.fetchRow(ctx, tx, entity, id)
	if err != nil || row == nil {
		return errorResult(mutationID, "SYNC_RETRYABLE", "gagal membaca data duplikat")
	}
	return Result{ID: mutationID, Status: "duplicate", Row: row}
}

func dataResult(mutationID, entityID string, seq int64, row json.RawMessage) Result {
	return Result{ID: mutationID, Status: "applied", Row: row, Seq: &seq}
}

func parentMissing(mutationID string) Result {
	return errorResult(mutationID, "SYNC_RETRYABLE", "parent belum ada")
}

// pgErrCode mengembalikan SQLSTATE PostgreSQL.
func pgErrCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func appErrResult(mutationID string, err error) Result {
	if appErr, ok := apperr.As(err); ok {
		return errorResult(mutationID, appErr.Code, appErr.Message)
	}
	if code := pgErrCode(err); code != "" {
		return errorResult(mutationID, code, "database menolak mutasi")
	}
	return errorResult(mutationID, "SYNC_RETRYABLE", "database sibuk")
}

func (s *Service) Pull(ctx context.Context, userID string, since int64, limit int) (PullResponse, error) {
	if since < 0 {
		return PullResponse{}, apperr.Validation("since tidak boleh negatif")
	}
	if limit == 0 {
		limit = defaultPullLimit
	}
	if limit < 1 || limit > maxPullLimit {
		return PullResponse{}, apperr.Validation("limit harus 1..500")
	}
	rows, err := s.pool.Query(ctx, `SELECT seq, entity::text, entity_id::text, op::text, rev, row::text
		FROM sync_changes WHERE user_id = $1 AND seq > $2
		ORDER BY seq ASC LIMIT $3`, userID, since, limit+1)
	if err != nil {
		return PullResponse{}, err
	}
	defer rows.Close()
	out := PullResponse{Changes: make([]Change, 0, limit), NextSeq: since}
	for rows.Next() {
		var c Change
		var rowText string
		if err := rows.Scan(&c.Seq, &c.Entity, &c.EntityID, &c.Op, &c.Rev, &rowText); err != nil {
			return PullResponse{}, err
		}
		c.Row = json.RawMessage(rowText)
		if len(out.Changes) == limit {
			out.HasMore = true
			break
		}
		out.Changes = append(out.Changes, c)
		out.NextSeq = c.Seq
	}
	if err := rows.Err(); err != nil {
		return PullResponse{}, err
	}
	return out, nil
}

func parseTimePtr(v *string) (*time.Time, error) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(*v))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func validateUUIDPtr(v *string) (*string, bool) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, true
	}
	clean := strings.TrimSpace(*v)
	if _, err := uuid.Parse(clean); err != nil {
		return nil, false
	}
	return &clean, true
}

func validateDate(v string) (string, bool) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(v))
	if err != nil {
		return "", false
	}
	return t.Format("2006-01-02"), true
}
