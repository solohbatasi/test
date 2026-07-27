-- name: GetUserByEmail :one
SELECT id, full_name, email, password_hash, status, last_login_at, password_changed_at, created_at, updated_at
FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT id, full_name, email, password_hash, status, last_login_at, password_changed_at, created_at, updated_at
FROM users WHERE id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (full_name, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, full_name, email, password_hash, status, last_login_at, password_changed_at, created_at, updated_at;

-- name: UpdateLastLogin :exec
UPDATE users SET last_login_at = now(), updated_at = now() WHERE id = $1;

-- name: UpdatePassword :exec
UPDATE users SET password_hash = $2, password_changed_at = now(), updated_at = now() WHERE id = $1;

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, csrf_token_hash, expires_at, ip_address, user_agent)
VALUES ($1, $2, $3, $4, NULLIF($5, '')::inet, $6)
RETURNING id, expires_at;

-- name: GetSessionByTokenHash :one
SELECT s.id, s.user_id, s.csrf_token_hash, s.expires_at, s.last_used_at,
       u.full_name, u.email, u.status
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now()
LIMIT 1;

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = now() WHERE id = $1 AND last_used_at < now() - interval '5 minutes';

-- name: RevokeSession :exec
UPDATE sessions SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: RevokeOtherUserSessions :exec
UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at < now() - interval '7 days' OR revoked_at < now() - interval '30 days';

-- name: GetUserAuthorization :many
SELECT DISTINCT r.key AS role_key, p.key AS permission_key
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
LEFT JOIN role_permissions rp ON rp.role_id = r.id
LEFT JOIN permissions p ON p.id = rp.permission_id
WHERE ur.user_id = $1
ORDER BY r.key, p.key;

-- name: CreatePasswordResetToken :exec
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3);

-- name: ConsumePasswordResetToken :one
UPDATE password_reset_tokens SET used_at = now()
WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
RETURNING user_id;

-- name: RecordAuthenticationAttempt :exec
INSERT INTO authentication_attempts (email_hash, ip_address, successful)
VALUES ($1, NULLIF($2, '')::inet, $3);

-- name: CountRecentAuthenticationFailures :one
SELECT count(*) FROM authentication_attempts
WHERE email_hash = $1 AND successful = false AND attempted_at > now() - $2::interval;

-- name: CreateAuditLog :exec
INSERT INTO audit_logs (actor_user_id, action, target_type, target_id, request_id, ip_address, user_agent, outcome, metadata)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::inet, $7, $8, $9);
