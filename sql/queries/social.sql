-- name: CreateSocialAccount :one
INSERT INTO engage.social_accounts (
    id, tenant_id, provider, handle, display_name, profile_url, status, connection_mode, capabilities, metadata,
    account_type, external_account_id, auth_status, approval_status, connected_by_user_id, approved_by_user_id,
    auth_expires_at, permissions
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18
) RETURNING id, tenant_id, provider, handle, display_name, profile_url, status, connection_mode, capabilities, metadata, last_synced_at, archived_at, created_at, updated_at, account_type, external_account_id, auth_status, approval_status, connected_by_user_id, approved_by_user_id, auth_expires_at, permissions;

-- name: GetSocialAccount :one
SELECT id, tenant_id, provider, handle, display_name, profile_url, status, connection_mode, capabilities, metadata, last_synced_at, archived_at, created_at, updated_at, account_type, external_account_id, auth_status, approval_status, connected_by_user_id, approved_by_user_id, auth_expires_at, permissions
FROM engage.social_accounts
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListSocialAccounts :many
SELECT id, tenant_id, provider, handle, display_name, profile_url, status, connection_mode, capabilities, metadata, last_synced_at, archived_at, created_at, updated_at, account_type, external_account_id, auth_status, approval_status, connected_by_user_id, approved_by_user_id, auth_expires_at, permissions, count(*) OVER()::int AS total_count
FROM engage.social_accounts
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND (sqlc.arg(provider)::text = '' OR provider = sqlc.arg(provider))
  AND (
    sqlc.arg(search)::text = ''
    OR lower(display_name) LIKE sqlc.arg(search)
    OR lower(handle) LIKE sqlc.arg(search)
  )
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: UpdateSocialAccount :one
UPDATE engage.social_accounts SET
    provider = $3,
    handle = $4,
    display_name = $5,
    profile_url = $6,
    status = $7,
    connection_mode = $8,
    capabilities = $9,
    metadata = $10,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, provider, handle, display_name, profile_url, status, connection_mode, capabilities, metadata, last_synced_at, archived_at, created_at, updated_at, account_type, external_account_id, auth_status, approval_status, connected_by_user_id, approved_by_user_id, auth_expires_at, permissions;

-- name: ArchiveSocialAccount :execrows
UPDATE engage.social_accounts
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: CreateSocialContentPillar :one
INSERT INTO engage.social_content_pillars (
    id, tenant_id, name, description, color, status
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING id, tenant_id, name, description, color, status, created_at, updated_at;

-- name: GetSocialContentPillar :one
SELECT id, tenant_id, name, description, color, status, created_at, updated_at
FROM engage.social_content_pillars
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListSocialContentPillars :many
SELECT id, tenant_id, name, description, color, status, created_at, updated_at, count(*) OVER()::int AS total_count
FROM engage.social_content_pillars
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND (
    sqlc.arg(search)::text = ''
    OR lower(name) LIKE sqlc.arg(search)
    OR lower(coalesce(description, '')) LIKE sqlc.arg(search)
  )
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: UpdateSocialContentPillar :one
UPDATE engage.social_content_pillars SET
    name = $3,
    description = $4,
    color = $5,
    status = $6,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, name, description, color, status, created_at, updated_at;

-- name: ArchiveSocialContentPillar :execrows
UPDATE engage.social_content_pillars
SET status = 'archived', updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: CreateSocialPost :one
INSERT INTO engage.social_posts (
    id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status,
    scheduled_at, owner_user_id, compliance_notes, utm_source, utm_medium, utm_campaign, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17
) RETURNING id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status, scheduled_at, published_at, published_url, owner_user_id, approved_by_user_id, approved_at, compliance_notes, utm_source, utm_medium, utm_campaign, metadata, archived_at, created_at, updated_at;

-- name: GetSocialPost :one
SELECT id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status, scheduled_at, published_at, published_url, owner_user_id, approved_by_user_id, approved_at, compliance_notes, utm_source, utm_medium, utm_campaign, metadata, archived_at, created_at, updated_at
FROM engage.social_posts
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListSocialPosts :many
SELECT id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status, scheduled_at, published_at, published_url, owner_user_id, approved_by_user_id, approved_at, compliance_notes, utm_source, utm_medium, utm_campaign, metadata, archived_at, created_at, updated_at, count(*) OVER()::int AS total_count
FROM engage.social_posts
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status))
  AND (
    sqlc.arg(search)::text = ''
    OR lower(title) LIKE sqlc.arg(search)
    OR lower(body) LIKE sqlc.arg(search)
    OR lower(objective) LIKE sqlc.arg(search)
  )
ORDER BY coalesce(scheduled_at, updated_at) DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: ListSocialPostsForCalendar :many
SELECT id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status, scheduled_at, published_at, published_url, owner_user_id, approved_by_user_id, approved_at, compliance_notes, utm_source, utm_medium, utm_campaign, metadata, archived_at, created_at, updated_at, count(*) OVER()::int AS total_count
FROM engage.social_posts
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND scheduled_at >= sqlc.arg(start_at)
  AND scheduled_at < sqlc.arg(end_at)
ORDER BY scheduled_at ASC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: UpdateSocialPost :one
UPDATE engage.social_posts SET
    pillar_id = $3,
    content_brief_id = $4,
    title = $5,
    body = $6,
    objective = $7,
    status = $8,
    approval_status = $9,
    publish_status = $10,
    scheduled_at = $11,
    published_at = $12,
    published_url = $13,
    owner_user_id = $14,
    approved_by_user_id = $15,
    approved_at = $16,
    compliance_notes = $17,
    utm_source = $18,
    utm_medium = $19,
    utm_campaign = $20,
    metadata = $21,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, pillar_id, content_brief_id, title, body, objective, status, approval_status, publish_status, scheduled_at, published_at, published_url, owner_user_id, approved_by_user_id, approved_at, compliance_notes, utm_source, utm_medium, utm_campaign, metadata, archived_at, created_at, updated_at;

-- name: ArchiveSocialPost :execrows
UPDATE engage.social_posts
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: UpsertSocialPostChannel :one
INSERT INTO engage.social_post_channels (
    id, tenant_id, post_id, social_account_id, provider, status, scheduled_at, metrics
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (tenant_id, post_id, social_account_id)
DO UPDATE SET
    provider = EXCLUDED.provider,
    status = EXCLUDED.status,
    scheduled_at = EXCLUDED.scheduled_at,
    updated_at = now()
RETURNING id, tenant_id, post_id, social_account_id, provider, status, provider_post_id, published_url, scheduled_at, published_at, metrics, last_metrics_at, error_message, created_at, updated_at;

-- name: ListSocialPostChannels :many
SELECT id, tenant_id, post_id, social_account_id, provider, status, provider_post_id, published_url, scheduled_at, published_at, metrics, last_metrics_at, error_message, created_at, updated_at
FROM engage.social_post_channels
WHERE tenant_id = $1 AND post_id = $2
ORDER BY created_at ASC;

-- name: DeleteSocialPostChannelsExcept :exec
DELETE FROM engage.social_post_channels
WHERE tenant_id = $1
  AND post_id = $2
  AND NOT (id = ANY($3::uuid[]));

-- name: UpdateSocialPostChannelResult :one
UPDATE engage.social_post_channels SET
    status = $3,
    provider_post_id = $4,
    published_url = $5,
    published_at = $6,
    metrics = $7,
    last_metrics_at = $8,
    error_message = $9,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING id, tenant_id, post_id, social_account_id, provider, status, provider_post_id, published_url, scheduled_at, published_at, metrics, last_metrics_at, error_message, created_at, updated_at;
