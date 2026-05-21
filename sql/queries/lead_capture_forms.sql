-- name: CreateLeadCaptureForm :one
INSERT INTO engage.lead_capture_forms (
    id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id, metadata, status
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14
)
RETURNING id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id,
    metadata, status, archived_at, created_at, updated_at;

-- name: GetLeadCaptureForm :one
SELECT id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id,
    metadata, status, archived_at, created_at, updated_at
FROM engage.lead_capture_forms
WHERE tenant_id = $1 AND id = $2 AND status = 'active';

-- name: GetLeadCaptureFormByKey :one
SELECT id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id,
    metadata, status, archived_at, created_at, updated_at
FROM engage.lead_capture_forms
WHERE form_key = $1 AND status = 'active';

-- name: ListLeadCaptureForms :many
SELECT id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id,
    metadata, status, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.lead_capture_forms
WHERE tenant_id = @tenant_id
    AND status = 'active'
    AND (@search::text = '%%' OR lower(name) LIKE @search::text OR lower(form_key) LIKE @search::text)
ORDER BY created_at DESC
LIMIT @limit_count OFFSET @offset_count;

-- name: UpdateLeadCaptureForm :one
UPDATE engage.lead_capture_forms
SET name = $3,
    default_source = $4,
    default_channel = $5,
    allowed_origins = $6,
    require_consent = $7,
    captcha_enabled = $8,
    daily_limit = $9,
    notify_user_id = $10,
    auto_assign_user_id = $11,
    metadata = $12,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active'
RETURNING id, tenant_id, name, form_key, default_source, default_channel, allowed_origins,
    require_consent, captcha_enabled, daily_limit, notify_user_id, auto_assign_user_id,
    metadata, status, archived_at, created_at, updated_at;

-- name: ArchiveLeadCaptureForm :execrows
UPDATE engage.lead_capture_forms
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active';
