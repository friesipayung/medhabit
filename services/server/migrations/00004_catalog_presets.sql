-- +goose Up
CREATE TABLE catalog_presets (
    id uuid PRIMARY KEY,
    status preset_status NOT NULL DEFAULT 'draft',
    name text NOT NULL,
    generic_name text NOT NULL DEFAULT '',
    rxterm text NOT NULL DEFAULT '',
    atc text NOT NULL DEFAULT '',
    dose_value numeric(12,3) NULL CHECK (dose_value IS NULL OR dose_value > 0),
    dose_unit text NOT NULL DEFAULT '',
    route text NOT NULL DEFAULT '',
    dosage_form text NOT NULL DEFAULT '',
    strength_note text NOT NULL DEFAULT '',
    default_schedule jsonb NULL,
    extra_meta jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz NULL,
    archived_at timestamptz NULL
);
CREATE INDEX catalog_presets_status_updated_idx ON catalog_presets (status, updated_at);
CREATE INDEX catalog_presets_name_idx ON catalog_presets (lower(name));

-- +goose Down
DROP TABLE IF EXISTS catalog_presets;
