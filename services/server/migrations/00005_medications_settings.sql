-- +goose Up
CREATE TABLE medications (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    name text NOT NULL,
    dose_value numeric(12,3) NOT NULL CHECK (dose_value > 0),
    dose_unit text NOT NULL,
    strength_note text NOT NULL DEFAULT '',
    route text NOT NULL DEFAULT '',
    dosage_form text NOT NULL DEFAULT '',
    meal_relation meal_relation NULL,
    as_needed boolean NOT NULL DEFAULT false,
    must_finish boolean NOT NULL DEFAULT false,
    start_date date NOT NULL,
    start_time time NOT NULL,
    end_date date NULL,
    notes text NOT NULL DEFAULT '',
    notes_reminder text NOT NULL DEFAULT '',
    color_tag text NOT NULL DEFAULT '',
    qty_per_dose numeric(12,3) NOT NULL DEFAULT 1 CHECK (qty_per_dose > 0),
    refill_threshold_qty numeric(12,3) NULL CHECK (refill_threshold_qty IS NULL OR refill_threshold_qty >= 0),
    refill_reminder boolean NOT NULL DEFAULT false,
    is_active boolean NOT NULL DEFAULT true,
    schedule jsonb NOT NULL,
    rev integer NOT NULL DEFAULT 1,
    created_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL,
    CONSTRAINT medications_dates_check CHECK (end_date IS NULL OR start_date <= end_date)
);
CREATE UNIQUE INDEX medications_unique_active_idx
    ON medications (patient_id, lower(name), dose_value, dose_unit) WHERE deleted_at IS NULL;
CREATE INDEX medications_patient_deleted_idx ON medications (patient_id, deleted_at);
CREATE INDEX medications_patient_active_idx ON medications (patient_id, is_active);
CREATE INDEX medications_owner_patient_idx ON medications (owner_id, patient_id);

CREATE TABLE settings (
    id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    quiet_start time NULL,
    quiet_end time NULL,
    advance_minutes integer NOT NULL DEFAULT 0 CHECK (advance_minutes >= 0),
    snooze_minutes jsonb NOT NULL DEFAULT '[5,10,30]'::jsonb,
    refill_reminder boolean NOT NULL DEFAULT true,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    rev integer NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS medications;
