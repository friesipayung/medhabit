-- +goose Up
CREATE TABLE patient_notes (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    note_date date NOT NULL,
    kind note_kind NOT NULL,
    text text NOT NULL,
    source log_source NOT NULL DEFAULT 'self',
    recorded_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    rev integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL
);
CREATE INDEX patient_notes_patient_date_idx ON patient_notes (patient_id, note_date);
CREATE INDEX patient_notes_owner_patient_idx ON patient_notes (owner_id, patient_id);

-- +goose Down
DROP TABLE IF EXISTS patient_notes;
