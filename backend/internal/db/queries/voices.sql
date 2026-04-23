-- name: CreateVoice :one
INSERT INTO voices (
    org_id,
    name,
    description,
    category,
    language,
    variant,
    r2_object_key
) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetAllSystemVoices :many
SELECT id, name, description, category, language, variant, r2_object_key
FROM voices
WHERE variant='CUSTOM'
AND org_id = sqlc.arg(org_id)
AND (
    COALESCE(sqlc.arg(search_query), '') = ''
    OR name ILIKE '%' || sqlc.arg(search_query) || '%'
    OR description ILIKE '%' || sqlc.arg(search_query) || '%'
)
ORDER BY created_at DESC;

-- name: GetAllCustomVoices :many
SELECT id, name, description, category, language, variant, r2_object_key
FROM voices
WHERE variant='CUSTOM'
AND org_id = sqlc.arg(org_id)
AND (
    COALESCE(sqlc.arg(search_query), '') = ''
    OR name ILIKE '%' || sqlc.arg(search_query) || '%'
    OR description ILIKE '%' || sqlc.arg(search_query) || '%'
)
ORDER BY created_at DESC;

-- name: GetAllVoices :many
SELECT id, name, description, category, language, variant, r2_object_key
FROM voices
WHERE (org_id = sqlc.arg(org_id) OR variant = 'SYSTEM')
AND (
    COALESCE(sqlc.arg(search_query), '') = ''
    OR name ILIKE '%' || sqlc.arg(search_query) || '%'
    OR description ILIKE '%' || sqlc.arg(search_query) || '%'
)
ORDER BY created_at DESC;

-- name: DeleteVoice :one
DELETE FROM voices
WHERE id = sqlc.arg(id) AND variant != 'SYSTEM' AND org_id = sqlc.arg(org_id) RETURNING r2_object_key;

-- name: GetVoiceByID :one
SELECT id, org_id, name, r2_object_key, variant FROM voices 
WHERE id = $1 
AND (
    variant='SYSTEM' 
    OR (
        org_id = $2 
        AND 
        variant='CUSTOM'
    )
);