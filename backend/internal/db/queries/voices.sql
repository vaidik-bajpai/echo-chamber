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