-- +goose Up
CREATE TABLE care_links (
    id uuid PRIMARY KEY,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    caregiver_id uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    invite_email citext NULL,
    relation text NOT NULL DEFAULT '',
    role care_role NOT NULL DEFAULT 'viewer',
    status care_status NOT NULL DEFAULT 'pending',
    invited_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invite_token_hash text NULL,
    invite_expires_at timestamptz NULL,
    decided_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL,
    CONSTRAINT care_links_accepted_caregiver_check
        CHECK (status <> 'accepted' OR caregiver_id IS NOT NULL)
);
CREATE UNIQUE INDEX care_links_one_accepted_pair_idx
    ON care_links (patient_id, caregiver_id)
    WHERE status = 'accepted' AND deleted_at IS NULL;
CREATE UNIQUE INDEX care_links_one_pending_invite_idx
    ON care_links (patient_id, lower(invite_email))
    WHERE status = 'pending' AND deleted_at IS NULL AND invite_email IS NOT NULL;
CREATE UNIQUE INDEX care_links_invite_token_hash_idx
    ON care_links (invite_token_hash) WHERE invite_token_hash IS NOT NULL;
CREATE INDEX care_links_caregiver_idx ON care_links (caregiver_id, status);
CREATE INDEX care_links_patient_idx ON care_links (patient_id, status);

-- Catatan: aturan caregiver_id <> patients.account_id dijaga di service Go
-- (PostgreSQL tidak mengizinkan CHECK yang membaca tabel lain).

CREATE TABLE care_alerts (
    id uuid PRIMARY KEY,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    care_link_id uuid NOT NULL REFERENCES care_links(id) ON DELETE CASCADE,
    caregiver_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('missed_streak')),
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz NULL
);
CREATE INDEX care_alerts_caregiver_read_idx ON care_alerts (caregiver_id, read_at);

-- +goose Down
DROP TABLE IF EXISTS care_alerts;
DROP TABLE IF EXISTS care_links;
