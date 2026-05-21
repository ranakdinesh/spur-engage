-- name: CreateAutomationEvent :one
INSERT INTO engage.automation_events (
    id, tenant_id, event_type, aggregate_type, aggregate_id, source, idempotency_key,
    payload, status, available_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,'pending',$9
)
ON CONFLICT (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL
DO UPDATE SET updated_at = engage.automation_events.updated_at
RETURNING id, tenant_id, event_type, aggregate_type, aggregate_id, source, idempotency_key,
    payload, status, attempts, available_at, processed_at, last_error, created_at, updated_at;

-- name: ListAutomationEvents :many
SELECT id, tenant_id, event_type, aggregate_type, aggregate_id, source, idempotency_key,
    payload, status, attempts, available_at, processed_at, last_error, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.automation_events
WHERE tenant_id = @tenant_id
    AND (@status::text = '' OR status = @status::text)
    AND (@event_type::text = '' OR event_type = @event_type::text)
    AND (@search::text = '%%' OR lower(event_type) LIKE @search::text OR lower(source) LIKE @search::text OR lower(aggregate_type) LIKE @search::text)
ORDER BY created_at DESC
LIMIT @limit_count OFFSET @offset_count;
