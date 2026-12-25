-- +goose Up
CREATE TABLE medication_logs (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    medication_id uuid NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
    schedule_time_id uuid NULL,
    slot_date date NULL,
    scheduled_hour smallint NULL CHECK (scheduled_hour IS NULL OR scheduled_hour BETWEEN 0 AND 23),
    scheduled_minute smallint NULL CHECK (scheduled_minute IS NULL OR scheduled_minute BETWEEN 0 AND 59),
    scheduled_tz text NULL,
    scheduled_at timestamptz NULL,
    status log_status NOT NULL,
    taken_at timestamptz NULL,
    skipped_reason text NULL,
    note text NULL,
    source log_source NOT NULL DEFAULT 'self',
    recorded_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    supersedes_id uuid NULL REFERENCES medication_logs(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    received_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL
);
CREATE UNIQUE INDEX medication_logs_occurrence_active_idx
    ON medication_logs (medication_id, schedule_time_id, slot_date, scheduled_hour, scheduled_minute)
    WHERE deleted_at IS NULL AND schedule_time_id IS NOT NULL;
CREATE INDEX medication_logs_patient_slot_idx ON medication_logs (patient_id, slot_date);
CREATE INDEX medication_logs_medication_taken_idx ON medication_logs (medication_id, taken_at);
CREATE INDEX medication_logs_owner_patient_idx ON medication_logs (owner_id, patient_id);

CREATE TABLE dose_events (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    medication_id uuid NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
    schedule_time_id uuid NULL,
    slot_date date NOT NULL,
    kind dose_event_kind NOT NULL,
    event_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    received_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX dose_events_patient_slot_idx ON dose_events (patient_id, slot_date);

CREATE TABLE stock_transactions (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    medication_id uuid NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
    kind stock_kind NOT NULL,
    delta numeric(12,3) NOT NULL,
    reason text NULL,
    occurred_at timestamptz NOT NULL,
    source log_source NOT NULL DEFAULT 'self',
    recorded_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    received_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_transactions_medication_occurred_idx
    ON stock_transactions (medication_id, occurred_at);
CREATE INDEX stock_transactions_patient_idx ON stock_transactions (patient_id);

-- +goose Down
DROP TABLE IF EXISTS stock_transactions;
DROP TABLE IF EXISTS dose_events;
DROP TABLE IF EXISTS medication_logs;
