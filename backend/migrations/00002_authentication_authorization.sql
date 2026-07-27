-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name text NOT NULL CHECK (length(trim(full_name)) BETWEEN 2 AND 160),
    email citext NOT NULL UNIQUE,
    password_hash text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'disabled')),
    last_login_at timestamptz,
    password_changed_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_roles (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    assigned_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);
CREATE INDEX user_roles_role_id_idx ON user_roles(role_id, user_id);

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    csrf_token_hash bytea NOT NULL CHECK (octet_length(csrf_token_hash) = 32),
    expires_at timestamptz NOT NULL,
    last_used_at timestamptz NOT NULL DEFAULT now(),
    ip_address inet,
    user_agent text NOT NULL DEFAULT '' CHECK (length(user_agent) <= 512),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_active_user_idx ON sessions(user_id, expires_at DESC) WHERE revoked_at IS NULL;
CREATE INDEX sessions_cleanup_idx ON sessions(expires_at);

CREATE TABLE password_reset_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX password_reset_active_user_idx ON password_reset_tokens(user_id, expires_at DESC) WHERE used_at IS NULL;

CREATE TABLE authentication_attempts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email_hash bytea NOT NULL CHECK (octet_length(email_hash) = 32),
    ip_address inet,
    successful boolean NOT NULL,
    attempted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX authentication_attempts_email_window_idx ON authentication_attempts(email_hash, attempted_at DESC);
CREATE INDEX authentication_attempts_ip_window_idx ON authentication_attempts(ip_address, attempted_at DESC);

CREATE TABLE audit_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action text NOT NULL CHECK (action ~ '^[a-z][a-z0-9_.]*$'),
    target_type text NOT NULL,
    target_id uuid,
    request_id text NOT NULL DEFAULT '',
    ip_address inet,
    user_agent text NOT NULL DEFAULT '' CHECK (length(user_agent) <= 512),
    outcome text NOT NULL CHECK (outcome IN ('success', 'failure')),
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_idx ON audit_logs(created_at DESC, id);
CREATE INDEX audit_logs_actor_idx ON audit_logs(actor_user_id, created_at DESC);

INSERT INTO permissions (key, description)
SELECT domain || '.' || action, initcap(replace(action, '_', ' ')) || ' ' || replace(domain, '_', ' ') || '.'
FROM unnest(ARRAY[
    'products','services','industries','case_studies','insights','careers',
    'applications','inquiries','media','navigation','settings','users','roles','audit_logs'
]) AS domain
CROSS JOIN unnest(ARRAY['view','create','update','publish','archive','delete']) AS action
ON CONFLICT (key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.key = 'super_administrator'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.key = 'content_manager'
  AND split_part(p.key, '.', 1) IN ('products','services','industries','case_studies','insights','careers','media','navigation')
  AND split_part(p.key, '.', 2) IN ('view','create','update','publish','archive')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.key = 'editor'
  AND split_part(p.key, '.', 1) IN ('products','services','industries','case_studies','insights','careers','media')
  AND split_part(p.key, '.', 2) IN ('view','create','update')
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS authentication_attempts;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS users;
