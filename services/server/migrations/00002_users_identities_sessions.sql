-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY,
    display_name text NOT NULL,
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    role user_role NOT NULL DEFAULT 'user',
    admin_scope text[] NULL,
    admin_granted_at timestamptz NULL,
    admin_granted_by uuid NULL REFERENCES users(id) ON DELETE SET NULL,
    is_active boolean NOT NULL DEFAULT true,
    last_login_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz NULL,
    CONSTRAINT users_admin_scope_check
        CHECK (admin_scope IS NULL OR admin_scope <@ ARRAY['users', 'catalog', 'notifications', 'reports']::text[]),
    CONSTRAINT users_admin_scope_role_check
        CHECK (role = 'admin' OR admin_scope IS NULL)
);
CREATE INDEX users_active_idx ON users (is_active) WHERE deleted_at IS NULL;

CREATE TABLE devices (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL DEFAULT '',
    platform text NOT NULL DEFAULT '',
    last_seen_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, id)
);
CREATE INDEX devices_user_idx ON devices (user_id);

CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client text NOT NULL CHECK (client IN ('mobile', 'admin')),
    device_id uuid NULL REFERENCES devices(id) ON DELETE SET NULL,
    refresh_hash text NOT NULL UNIQUE,
    refresh_expires_at timestamptz NOT NULL,
    rotated_from uuid NULL REFERENCES sessions(id) ON DELETE SET NULL,
    revoked_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz NULL
);
CREATE INDEX sessions_user_revoked_idx ON sessions (user_id, revoked_at);
CREATE INDEX sessions_refresh_hash_idx ON sessions (refresh_hash);

CREATE TABLE identities (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider text NOT NULL,
    subject text NOT NULL,
    email citext NULL,
    email_verified boolean NOT NULL DEFAULT false,
    password_hash text NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT identities_provider_subject_key UNIQUE (provider, subject),
    CONSTRAINT identities_provider_email_key UNIQUE (provider, email),
    CONSTRAINT identities_password_hash_check
        CHECK (provider <> 'password' OR password_hash IS NOT NULL)
);
CREATE INDEX identities_user_idx ON identities (user_id);

-- +goose Down
DROP TABLE IF EXISTS identities;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS users;
