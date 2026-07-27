-- name: ListUsers :many
SELECT u.id, u.full_name, u.email, u.status, u.last_login_at, u.created_at, u.updated_at,
       COALESCE(array_agg(DISTINCT r.key) FILTER (WHERE r.key IS NOT NULL), '{}')::text[] AS roles
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
GROUP BY u.id
ORDER BY u.created_at DESC, u.id
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users SET full_name = $2, email = $3, status = $4, updated_at = now()
WHERE id = $1
RETURNING id, full_name, email, status, last_login_at, created_at, updated_at;

-- name: AssignRole :exec
INSERT INTO user_roles (user_id, role_id, assigned_by)
SELECT $1, id, $3 FROM roles WHERE key = $2
ON CONFLICT (user_id, role_id) DO NOTHING;

-- name: RemoveRole :exec
DELETE FROM user_roles
WHERE user_id = $1 AND role_id = (SELECT id FROM roles WHERE key = $2);

-- name: CountActiveSuperAdministrators :one
SELECT count(DISTINCT u.id)
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE r.key = 'super_administrator' AND u.status = 'active';
