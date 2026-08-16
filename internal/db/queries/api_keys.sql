-- name: GetApiKeyWithTeam :one
SELECT 
    ak.id AS api_key_id,
    ak.key_hash,
    ak.team_id,
    t.name AS team_name
FROM api_keys ak
JOIN teams t ON ak.team_id = t.id
WHERE ak.key_hash = $1 AND ak.revoked_at IS NULL;

-- name: CreateApiKey :one
INSERT INTO api_keys (
    id, team_id, name, key_hash, key_prefix
) VALUES (
    @id::uuid, @team_id::uuid, @name, @key_hash, @key_prefix
)
RETURNING *;

-- name: ListAPIKeys :many
SELECT id, team_id, name, key_prefix, created_at, revoked_at
FROM api_keys
WHERE team_id = @team_id::uuid AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: RevokeAPIKey :one
UPDATE api_keys
SET revoked_at = NOW()
WHERE id = @id::uuid AND team_id = @team_id::uuid
RETURNING key_hash;