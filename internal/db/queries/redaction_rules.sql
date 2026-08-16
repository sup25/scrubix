-- name: ListRedactionRules :many
SELECT id, team_id, name, pattern, replacement, is_builtin, enabled, created_at
FROM redaction_rules
WHERE team_id = @team_id::uuid
ORDER BY created_at DESC;

-- name: GetEnabledRedactionRules :many
SELECT id, name, pattern, replacement
FROM redaction_rules
WHERE team_id = @team_id::uuid AND enabled = true;

-- name: CreateRedactionRule :one
INSERT INTO redaction_rules (id, team_id, name, pattern, replacement)
VALUES (gen_random_uuid(), @team_id::uuid, @name, @pattern, @replacement)
RETURNING *;

-- name: ToggleRedactionRule :one
UPDATE redaction_rules
SET enabled = @enabled
WHERE id = @id::uuid AND team_id = @team_id::uuid
RETURNING *;

-- name: DeleteRedactionRule :exec
DELETE FROM redaction_rules
WHERE id = @id::uuid AND team_id = @team_id::uuid;