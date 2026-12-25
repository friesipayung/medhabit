package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
)

// Preset adalah preset katalog obat.
type Preset struct {
	ID              string           `json:"id"`
	Status          string           `json:"status"`
	Name            string           `json:"name"`
	GenericName     string           `json:"generic_name"`
	RxTerm          string           `json:"rxterm"`
	ATC             string           `json:"atc"`
	DoseValue       *decimal.Decimal `json:"dose_value"`
	DoseUnit        string           `json:"dose_unit"`
	Route           string           `json:"route"`
	DosageForm      string           `json:"dosage_form"`
	StrengthNote    string           `json:"strength_note"`
	DefaultSchedule json.RawMessage  `json:"default_schedule"`
	ExtraMeta       json.RawMessage  `json:"extra_meta"`
	CreatedBy       *string          `json:"created_by"`
	UpdatedBy       *string          `json:"updated_by"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	PublishedAt     *time.Time       `json:"published_at"`
	ArchivedAt      *time.Time       `json:"archived_at"`
}

const presetColumns = `id::text, status::text, name, generic_name, rxterm, atc,
	coalesce(dose_value::text, ''), dose_unit, route, dosage_form, strength_note,
	coalesce(default_schedule, 'null'::jsonb), extra_meta,
	created_by::text, updated_by::text, created_at, updated_at, published_at, archived_at`

func scanPreset(row pgx.Row) (Preset, error) {
	var p Preset
	var dose, sched string
	var extra []byte
	err := row.Scan(&p.ID, &p.Status, &p.Name, &p.GenericName, &p.RxTerm, &p.ATC,
		&dose, &p.DoseUnit, &p.Route, &p.DosageForm, &p.StrengthNote, &sched, &extra,
		&p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt, &p.PublishedAt, &p.ArchivedAt)
	if err != nil {
		return Preset{}, err
	}
	if strings.TrimSpace(dose) != "" {
		d, err := decimal.NewFromString(dose)
		if err != nil {
			return Preset{}, err
		}
		p.DoseValue = &d
	}
	if strings.TrimSpace(sched) != "" && strings.TrimSpace(sched) != "null" {
		p.DefaultSchedule = append(json.RawMessage(nil), []byte(sched)...)
	}
	if len(extra) > 0 {
		p.ExtraMeta = append(json.RawMessage(nil), extra...)
	}
	return p, nil
}

func (s *Service) getPresetTx(ctx context.Context, tx pgx.Tx, id string, lock bool) (Preset, error) {
	q := `SELECT ` + presetColumns + ` FROM catalog_presets WHERE id = $1`
	if lock {
		q += ` FOR UPDATE`
	}
	p, err := scanPreset(tx.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Preset{}, apperr.NotFound("preset tidak ditemukan")
	}
	if err != nil {
		return Preset{}, apperr.Internal("gagal membaca preset")
	}
	return p, nil
}

// PresetList adalah hasil daftar preset admin.
type PresetList struct {
	Presets  []Preset `json:"presets"`
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// ListPresets menampilkan preset katalog untuk admin.
func (s *Service) ListPresets(ctx context.Context, status, q string, page int) (PresetList, error) {
	page, pageSize := pageValues(page)
	where := []string{"true"}
	args := []any{}
	next := func(v any) string {
		args = append(args, v)
		return "$" + itoa(len(args))
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" {
		if status != "draft" && status != "published" && status != "archived" {
			return PresetList{}, apperr.Validation("status preset tidak valid")
		}
		where = append(where, "status::text = "+next(status))
	}
	q = strings.TrimSpace(q)
	if q != "" {
		p := next(q)
		where = append(where, "(name ILIKE '%' || "+p+" || '%' OR generic_name ILIKE '%' || "+p+" || '%')")
	}
	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM catalog_presets WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return PresetList{}, apperr.Internal("gagal menghitung preset")
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx, `SELECT `+presetColumns+` FROM catalog_presets
		WHERE `+whereSQL+` ORDER BY updated_at DESC, id DESC
		LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return PresetList{}, apperr.Internal("gagal membaca preset")
	}
	defer rows.Close()
	out := PresetList{Presets: make([]Preset, 0), Total: total, Page: page, PageSize: pageSize}
	for rows.Next() {
		p, err := scanPreset(rows)
		if err != nil {
			return PresetList{}, apperr.Internal("gagal membaca preset")
		}
		out.Presets = append(out.Presets, p)
	}
	if err := rows.Err(); err != nil {
		return PresetList{}, apperr.Internal("gagal membaca preset")
	}
	return out, nil
}

// PresetInput adalah data buat/ubah preset.
type PresetInput struct {
	Name            *string          `json:"name"`
	GenericName     *string          `json:"generic_name"`
	RxTerm          *string          `json:"rxterm"`
	ATC             *string          `json:"atc"`
	DoseValue       *decimal.Decimal `json:"dose_value"`
	DoseUnit        *string          `json:"dose_unit"`
	Route           *string          `json:"route"`
	DosageForm      *string          `json:"dosage_form"`
	StrengthNote    *string          `json:"strength_note"`
	DefaultSchedule *json.RawMessage `json:"default_schedule"`
	ExtraMeta       *json.RawMessage `json:"extra_meta"`
	Reason          string           `json:"reason"`
}

func validatePresetInput(in PresetInput, creating bool) error {
	if strings.TrimSpace(in.Reason) == "" {
		return apperr.Validation("reason wajib diisi")
	}
	if creating {
		if in.Name == nil || strings.TrimSpace(*in.Name) == "" {
			return apperr.Validation("name wajib diisi")
		}
	}
	if in.Name != nil && (strings.TrimSpace(*in.Name) == "" || len([]rune(*in.Name)) > 200) {
		return apperr.Validation("name tidak valid")
	}
	if in.DoseValue != nil && !in.DoseValue.GreaterThan(decimal.Zero) {
		return apperr.Validation("dose_value harus lebih dari 0")
	}
	if in.DefaultSchedule != nil && len(*in.DefaultSchedule) > 0 {
		raw := strings.TrimSpace(string(*in.DefaultSchedule))
		if raw != "" && raw != "null" && !json.Valid([]byte(raw)) {
			return apperr.Validation("default_schedule harus JSON valid")
		}
	}
	if in.ExtraMeta != nil && len(*in.ExtraMeta) > 0 {
		if !json.Valid([]byte(strings.TrimSpace(string(*in.ExtraMeta)))) {
			return apperr.Validation("extra_meta harus JSON valid")
		}
	}
	return nil
}

func strPtr(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}

// CreatePreset membuat preset draft baru; reason wajib dan diaudit.
func (s *Service) CreatePreset(ctx context.Context, actor Actor, in PresetInput) (Preset, error) {
	if err := validatePresetInput(in, true); err != nil {
		return Preset{}, err
	}
	schedule := "null"
	if in.DefaultSchedule != nil && len(*in.DefaultSchedule) > 0 {
		schedule = strings.TrimSpace(string(*in.DefaultSchedule))
		if schedule == "" {
			schedule = "null"
		}
	}
	extra := "{}"
	if in.ExtraMeta != nil && len(*in.ExtraMeta) > 0 {
		extra = strings.TrimSpace(string(*in.ExtraMeta))
		if extra == "" {
			extra = "{}"
		}
	}
	var dose any
	if in.DoseValue != nil {
		dose = in.DoseValue.String()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Preset{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	id := domain.NewID()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_presets
		(id, status, name, generic_name, rxterm, atc, dose_value, dose_unit, route,
		 dosage_form, strength_note, default_schedule, extra_meta, created_by, updated_by)
		VALUES ($1, 'draft', $2, $3, $4, $5, $6::numeric, $7, $8, $9, $10, $11::jsonb, $12::jsonb, $13, $13)`,
		id, strPtr(in.Name), strPtr(in.GenericName), strPtr(in.RxTerm), strPtr(in.ATC),
		dose, strPtr(in.DoseUnit), strPtr(in.Route), strPtr(in.DosageForm),
		strPtr(in.StrengthNote), schedule, extra, actor.ID)
	if err != nil {
		return Preset{}, apperr.Internal("gagal menyimpan preset")
	}
	p, err := s.getPresetTx(ctx, tx, id, false)
	if err != nil {
		return Preset{}, err
	}
	raw, _ := json.Marshal(p)
	state := json.RawMessage(raw)
	if err := s.writeAuditTx(ctx, tx, actor, "catalog.create", "catalog_preset", &id, nil, &state, in.Reason); err != nil {
		return Preset{}, apperr.Internal("gagal mencatat audit")
	}
	if err := tx.Commit(ctx); err != nil {
		return Preset{}, apperr.Internal("gagal menyimpan preset")
	}
	return p, nil
}

// UpdatePreset mengubah preset draft/published dengan reason wajib.
func (s *Service) UpdatePreset(ctx context.Context, actor Actor, id string, in PresetInput) (Preset, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Preset{}, apperr.Validation("preset id harus UUID")
	}
	if err := validatePresetInput(in, false); err != nil {
		return Preset{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Preset{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	before, err := s.getPresetTx(ctx, tx, id, true)
	if err != nil {
		return Preset{}, err
	}
	if before.Status == "archived" {
		return Preset{}, apperr.Validation("preset arsip tidak dapat diubah")
	}
	updated := before
	if in.Name != nil {
		updated.Name = strings.TrimSpace(*in.Name)
	}
	if in.GenericName != nil {
		updated.GenericName = strings.TrimSpace(*in.GenericName)
	}
	if in.RxTerm != nil {
		updated.RxTerm = strings.TrimSpace(*in.RxTerm)
	}
	if in.ATC != nil {
		updated.ATC = strings.TrimSpace(*in.ATC)
	}
	if in.DoseValue != nil {
		d := *in.DoseValue
		updated.DoseValue = &d
	}
	if in.DoseUnit != nil {
		updated.DoseUnit = strings.TrimSpace(*in.DoseUnit)
	}
	if in.Route != nil {
		updated.Route = strings.TrimSpace(*in.Route)
	}
	if in.DosageForm != nil {
		updated.DosageForm = strings.TrimSpace(*in.DosageForm)
	}
	if in.StrengthNote != nil {
		updated.StrengthNote = strings.TrimSpace(*in.StrengthNote)
	}
	if in.DefaultSchedule != nil {
		raw := strings.TrimSpace(string(*in.DefaultSchedule))
		if raw == "null" || raw == "" {
			updated.DefaultSchedule = nil
		} else {
			updated.DefaultSchedule = append(json.RawMessage(nil), []byte(raw)...)
		}
	}
	if in.ExtraMeta != nil {
		raw := strings.TrimSpace(string(*in.ExtraMeta))
		if raw == "" || raw == "null" {
			updated.ExtraMeta = json.RawMessage(`{}`)
		} else {
			updated.ExtraMeta = append(json.RawMessage(nil), []byte(raw)...)
		}
	}
	var dose any
	if updated.DoseValue != nil {
		dose = updated.DoseValue.String()
	}
	schedule := "null"
	if len(updated.DefaultSchedule) > 0 {
		schedule = string(updated.DefaultSchedule)
	}
	extra := "{}"
	if len(updated.ExtraMeta) > 0 {
		extra = string(updated.ExtraMeta)
	}
	_, err = tx.Exec(ctx, `UPDATE catalog_presets SET
		name = $2, generic_name = $3, rxterm = $4, atc = $5, dose_value = $6::numeric,
		dose_unit = $7, route = $8, dosage_form = $9, strength_note = $10,
		default_schedule = $11::jsonb, extra_meta = $12::jsonb, updated_by = $13, updated_at = now()
		WHERE id = $1`, id, updated.Name, updated.GenericName, updated.RxTerm, updated.ATC,
		dose, updated.DoseUnit, updated.Route, updated.DosageForm, updated.StrengthNote,
		schedule, extra, actor.ID)
	if err != nil {
		return Preset{}, apperr.Internal("gagal memperbarui preset")
	}
	after, err := s.getPresetTx(ctx, tx, id, false)
	if err != nil {
		return Preset{}, err
	}
	beforeRaw, _ := json.Marshal(before)
	afterRaw, _ := json.Marshal(after)
	beforeState := json.RawMessage(beforeRaw)
	afterState := json.RawMessage(afterRaw)
	if err := s.writeAuditTx(ctx, tx, actor, "catalog.update", "catalog_preset", &id,
		&beforeState, &afterState, in.Reason); err != nil {
		return Preset{}, apperr.Internal("gagal mencatat audit")
	}
	if err := tx.Commit(ctx); err != nil {
		return Preset{}, apperr.Internal("gagal menyimpan preset")
	}
	return after, nil
}

// PublishPreset menerbitkan draft menjadi published.
func (s *Service) PublishPreset(ctx context.Context, actor Actor, id, reason string) (Preset, error) {
	return s.transitionPreset(ctx, actor, id, reason, "published")
}

// ArchivePreset mengarsipkan preset.
func (s *Service) ArchivePreset(ctx context.Context, actor Actor, id, reason string) (Preset, error) {
	return s.transitionPreset(ctx, actor, id, reason, "archived")
}

func (s *Service) transitionPreset(ctx context.Context, actor Actor, id, reason, target string) (Preset, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Preset{}, apperr.Validation("preset id harus UUID")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Preset{}, apperr.Validation("reason wajib diisi")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Preset{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	before, err := s.getPresetTx(ctx, tx, id, true)
	if err != nil {
		return Preset{}, err
	}
	if before.Status == "archived" {
		return Preset{}, apperr.Conflict("preset sudah diarsipkan")
	}
	if target == "published" && before.Status != "draft" {
		return Preset{}, apperr.Conflict("preset belum berstatus draft")
	}
	action := "catalog.publish"
	if target == "published" {
		_, err = tx.Exec(ctx, `UPDATE catalog_presets SET status = 'published', published_at = now(),
			archived_at = NULL, updated_by = $2, updated_at = now() WHERE id = $1`, id, actor.ID)
	} else {
		action = "catalog.archive"
		_, err = tx.Exec(ctx, `UPDATE catalog_presets SET status = 'archived', archived_at = now(),
			updated_by = $2, updated_at = now() WHERE id = $1`, id, actor.ID)
	}
	if err != nil {
		return Preset{}, apperr.Internal("gagal memperbarui status preset")
	}
	after, err := s.getPresetTx(ctx, tx, id, false)
	if err != nil {
		return Preset{}, err
	}
	beforeRaw, _ := json.Marshal(before)
	afterRaw, _ := json.Marshal(after)
	beforeState := json.RawMessage(beforeRaw)
	afterState := json.RawMessage(afterRaw)
	if err := s.writeAuditTx(ctx, tx, actor, action, "catalog_preset", &id,
		&beforeState, &afterState, reason); err != nil {
		return Preset{}, apperr.Internal("gagal mencatat audit")
	}
	if err := tx.Commit(ctx); err != nil {
		return Preset{}, apperr.Internal("gagal menyimpan preset")
	}
	return after, nil
}
