-- name: ListProviders :many
SELECT * FROM providers ORDER BY created_at DESC;

-- name: GetProvider :one
SELECT * FROM providers WHERE id = $1;

-- name: GetProviderBySlug :one
SELECT * FROM providers WHERE slug = $1;

-- name: CreateProvider :one
INSERT INTO providers (name, slug, base_url, enabled, config)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateProvider :one
UPDATE providers SET
    name = $2,
    base_url = $3,
    enabled = $4,
    config = $5,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteProvider :exec
DELETE FROM providers WHERE id = $1;
