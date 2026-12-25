-- +goose Up
CREATE TABLE user_sync_state (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    last_seq bigint NOT NULL DEFAULT 0
);

CREATE TABLE sync_changes (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seq bigint NOT NULL,
    entity sync_entity NOT NULL,
    entity_id uuid NOT NULL,
    op sync_op NOT NULL,
    rev integer NULL,
    row jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, seq)
);
CREATE INDEX sync_changes_user_seq_idx ON sync_changes (user_id, seq);

CREATE TABLE sync_mutations (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id uuid NULL,
    result jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_mutations_created_idx ON sync_mutations (created_at);

-- +goose Down
DROP TABLE IF EXISTS sync_mutations;
DROP TABLE IF EXISTS sync_changes;
DROP TABLE IF EXISTS user_sync_state;
