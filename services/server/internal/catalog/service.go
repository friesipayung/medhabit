// Package catalog membaca preset katalog yang sudah dipublikasikan.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
)

// Service membaca catalog_presets published.
type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Preset adalah preset katalog publik.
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
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	PublishedAt     *time.Time       `json:"published_at"`
}

const columns = `id::text, status::text, name, generic_name, rxterm, atc,
	coalesce(dose_value::text, ''), dose_unit, route, dosage_form, strength_note,
	coalesce(default_schedule, 'null'::jsonb), extra_meta, created_at, updated_at, published_at`

func scanPreset(row pgx.Row) (Preset, error) {
	var p Preset
	var dose, sched string
	var extra []byte
	err := row.Scan(&p.ID, &p.Status, &p.Name, &p.GenericName, &p.RxTerm, &p.ATC,
		&dose, &p.DoseUnit, &p.Route, &p.DosageForm, &p.StrengthNote, &sched, &extra,
		&p.CreatedAt, &p.UpdatedAt, &p.PublishedAt)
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

// ListPublished mengembalikan preset published yang berubah setelah updatedSince.
func (s *Service) ListPublished(ctx context.Context, updatedSince string) ([]Preset, error) {
	var since *time.Time
	if strings.TrimSpace(updatedSince) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(updatedSince))
		if err != nil {
			return nil, apperr.Validation("updated_since harus RFC3339")
		}
		since = &t
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM catalog_presets
		WHERE status = 'published' AND ($1::timestamptz IS NULL OR updated_at > $1)
		ORDER BY updated_at DESC, id DESC LIMIT 500`, since)
	if err != nil {
		return nil, apperr.Internal("gagal membaca katalog")
	}
	defer rows.Close()
	list := make([]Preset, 0)
	for rows.Next() {
		p, err := scanPreset(rows)
		if err != nil {
			return nil, apperr.Internal("gagal membaca katalog")
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca katalog")
	}
	return list, nil
}

// GetPublished mengambil satu preset published.
func (s *Service) GetPublished(ctx context.Context, id string) (Preset, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Preset{}, apperr.Validation("preset id harus UUID")
	}
	p, err := scanPreset(s.pool.QueryRow(ctx, `SELECT `+columns+`
		FROM catalog_presets WHERE id = $1 AND status = 'published'`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Preset{}, apperr.NotFound("preset tidak ditemukan")
	}
	if err != nil {
		return Preset{}, apperr.Internal("gagal membaca preset")
	}
	return p, nil
}
