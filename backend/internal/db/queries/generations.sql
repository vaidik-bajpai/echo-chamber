-- name: GetGenerationByID :one
SELECT 
    id,
    voice_id,
    text,
    voice_name,
    temperature,
    top_p,
    top_k,
    repetition_penalty,
    created_at,
    updated_at
FROM generations 
WHERE id = $1 AND org_id = $2;

-- name: GetAllGenerations :many
SELECT 
    id,
    voice_id,
    text,
    voice_name,
    temperature,
    top_p,
    top_k,
    repetition_penalty,
    created_at,
    updated_at
FROM generations
WHERE org_id = $1
ORDER BY created_at DESC;

-- name: CreateGeneration :one
INSERT INTO generations (
    org_id,
    voice_id,
    text,
    voice_name,
    temperature, 
    top_p,
    top_k,
    repetition_penalty
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateGeneration :exec
UPDATE generations SET r2_object_key = $2 WHERE id = $1;

-- name: GetCompleteGenByID :one
SELECT 
    id,
    org_id,
    voice_id,
    r2_object_key,
    text,
    voice_name,
    temperature,
    top_p,
    top_k,
    repetition_penalty,
    created_at,
    updated_at
FROM generations 
WHERE id = $1 AND org_id = $2;