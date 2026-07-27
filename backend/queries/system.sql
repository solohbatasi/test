-- name: DatabaseHealth :one
SELECT 1::integer AS healthy;

-- name: GetPublicSettings :many
SELECT key, value, value_type, updated_at
FROM site_settings
WHERE is_public = true
  AND (
    key NOT LIKE 'microsoft_partner_%'
    OR EXISTS (
      SELECT 1
      FROM site_settings AS verification
      WHERE verification.key = 'microsoft_partner_verified'
        AND verification.value = 'true'::jsonb
    )
  )
ORDER BY key ASC
LIMIT $1 OFFSET $2;
