-- +goose Up
CREATE TABLE patients (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    display_name text NOT NULL,
    birth_date date NULL,
    sex sex NULL,
    relation text NOT NULL DEFAULT 'self'
        CHECK (relation IN ('self', 'child', 'parent', 'spouse', 'sibling', 'friend', 'cadre', 'other')),
    is_self boolean NOT NULL DEFAULT false,
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    rev integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL
);
CREATE UNIQUE INDEX patients_one_self_per_account_idx
    ON patients (account_id) WHERE is_self AND deleted_at IS NULL;
CREATE INDEX patients_account_deleted_idx ON patients (account_id, deleted_at);

-- +goose Down
DROP TABLE IF EXISTS patients;
