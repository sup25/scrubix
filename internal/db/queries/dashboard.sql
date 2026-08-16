-- name: GetDashboardStats :one
SELECT 
    COUNT(*)::bigint as total_requests,
    COALESCE(SUM(CASE WHEN pii_detected = TRUE THEN 1 ELSE 0 END), 0)::bigint as pii_detected,
    COALESCE(SUM(cost_usd), 0.0)::numeric as total_cost,
    COALESCE(SUM(prompt_tokens + completion_tokens), 0)::bigint as total_tokens
FROM audit_logs
WHERE team_id = $1;

-- name: GetRecentLogs :many
SELECT id, model, provider, pii_detected, cost_usd, created_at
FROM audit_logs
WHERE team_id = $1
ORDER BY created_at DESC
LIMIT 5;