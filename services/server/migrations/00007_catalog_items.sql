-- +goose Up
CREATE TABLE catalog_items (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL,
    generic_name text NOT NULL DEFAULT '',
    dose_value numeric(12,3) NOT NULL CHECK (dose_value > 0),
    dose_unit text NOT NULL,
    route text NOT NULL DEFAULT '',
    dosage_form text NOT NULL DEFAULT '',
    strength_note text NOT NULL DEFAULT '',
    default_schedule jsonb NULL,
    rev integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL
);
CREATE UNIQUE INDEX catalog_items_owner_name_active_idx
    ON catalog_items (owner_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX catalog_items_owner_idx ON catalog_items (owner_id, deleted_at);

-- +goose Down
DROP TABLE IF EXISTS catalog_items;
