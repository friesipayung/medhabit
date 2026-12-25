// Command seed-catalog memasukkan preset katalog contoh secara idempoten.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/db"
)

type seedPreset struct {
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
}

func main() {
	file := flag.String("file", "deploy/catalog-seed.json", "file JSON preset katalog")
	flag.Parse()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL wajib diisi")
		os.Exit(1)
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		slog.Error("baca file seed", "err", err)
		os.Exit(1)
	}
	var presets []seedPreset
	if err := json.Unmarshal(raw, &presets); err != nil {
		slog.Error("parse file seed", "err", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	inserted, skipped := 0, 0
	for _, p := range presets {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT exists(SELECT 1 FROM catalog_presets
			WHERE lower(name) = lower($1) AND lower(generic_name) = lower($2))`,
			name, strings.TrimSpace(p.GenericName)).Scan(&exists); err != nil {
			slog.Error("cek preset", "err", err)
			os.Exit(1)
		}
		if exists {
			skipped++
			continue
		}
		var dose any
		if p.DoseValue != nil {
			dose = p.DoseValue.String()
		}
		sched := "null"
		if len(p.DefaultSchedule) > 0 && strings.TrimSpace(string(p.DefaultSchedule)) != "" {
			sched = string(p.DefaultSchedule)
		}
		extra := "{}"
		if len(p.ExtraMeta) > 0 && strings.TrimSpace(string(p.ExtraMeta)) != "" {
			extra = string(p.ExtraMeta)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO catalog_presets
			(id, status, name, generic_name, rxterm, atc, dose_value, dose_unit, route,
			 dosage_form, strength_note, default_schedule, extra_meta, published_at)
			VALUES ($1, 'published', $2, $3, $4, $5, $6::numeric, $7, $8, $9, $10,
			 $11::jsonb, $12::jsonb, now())`,
			domain.NewID(), name, strings.TrimSpace(p.GenericName), strings.TrimSpace(p.RxTerm),
			strings.TrimSpace(p.ATC), dose, strings.TrimSpace(p.DoseUnit), strings.TrimSpace(p.Route),
			strings.TrimSpace(p.DosageForm), strings.TrimSpace(p.StrengthNote), sched, extra); err != nil {
			slog.Error("insert preset", "name", name, "err", err)
			os.Exit(1)
		}
		inserted++
	}
	fmt.Printf("seed katalog selesai: inserted=%d skipped=%d\n", inserted, skipped)
}
