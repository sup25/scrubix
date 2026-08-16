-- name: ListWebhookAlerts :many
SELECT id, team_id, event_type, url, secret, enabled, created_at
FROM webhook_alerts
WHERE team_id = @team_id::uuid
ORDER BY created_at DESC;

-- name: GetEnabledWebhookAlerts :many
SELECT id, url, secret
FROM webhook_alerts
WHERE team_id = @team_id::uuid AND event_type = @event_type AND enabled = true;

-- name: CreateWebhookAlert :one
INSERT INTO webhook_alerts (id, team_id, event_type, url, secret)
VALUES (gen_random_uuid(), @team_id::uuid, @event_type, @url, @secret)
RETURNING *;

-- name: ToggleWebhookAlert :one
UPDATE webhook_alerts
SET enabled = @enabled
WHERE id = @id::uuid AND team_id = @team_id::uuid
RETURNING *;

-- name: DeleteWebhookAlert :exec
DELETE FROM webhook_alerts
WHERE id = @id::uuid AND team_id = @team_id::uuid;