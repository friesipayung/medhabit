-- +goose Up
CREATE TABLE audit_logs (
    id uuid PRIMARY KEY,
    actor_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_role text NOT NULL,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid NULL,
    patient_id uuid NULL REFERENCES patients(id) ON DELETE SET NULL,
    reason text NULL,
    before_state jsonb NULL,
    after_state jsonb NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_actor_created_idx ON audit_logs (actor_id, created_at);
CREATE INDEX audit_logs_patient_created_idx ON audit_logs (patient_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS audit_logs;
