-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    key text NOT NULL UNIQUE CHECK (key ~ '^[a-z][a-z0-9_]*$'),
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    system_role boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE permissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    key text NOT NULL UNIQUE CHECK (key ~ '^[a-z][a-z0-9_.]*$'),
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
    role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE site_settings (
    key text PRIMARY KEY CHECK (key ~ '^[a-z][a-z0-9_]*$'),
    value jsonb NOT NULL,
    value_type text NOT NULL CHECK (value_type IN ('boolean', 'string', 'number', 'json')),
    is_public boolean NOT NULL DEFAULT false,
    updated_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO roles (key, name, description, system_role)
VALUES
    ('super_administrator', 'Super Administrator', 'Full platform administration.', true),
    ('content_manager', 'Content Manager', 'Manages and publishes approved content.', true),
    ('editor', 'Editor', 'Creates and updates draft content.', true);

INSERT INTO permissions (key, description)
VALUES
    ('health.read', 'Read operational health where authorized.'),
    ('settings.read', 'Read site settings.'),
    ('settings.update', 'Update site settings.'),
    ('users.manage', 'Manage administration users.'),
    ('roles.manage', 'Manage roles and permissions.'),
    ('audit.read', 'Read audit events.');

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE roles.key = 'super_administrator';

INSERT INTO site_settings (key, value, value_type, is_public)
VALUES
    ('microsoft_partner_verified', 'false'::jsonb, 'boolean', true),
    ('microsoft_partner_name', 'null'::jsonb, 'string', false),
    ('microsoft_partner_badge', 'null'::jsonb, 'string', false),
    ('microsoft_partner_url', 'null'::jsonb, 'string', false);

-- +goose Down
DROP TABLE IF EXISTS site_settings;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
