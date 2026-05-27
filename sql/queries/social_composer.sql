-- name: CreateSocialAsset :one
INSERT INTO engage.social_assets (
    id, tenant_id, asset_type, source, object_id, object_key, external_url, filename, content_type,
    size_bytes, width, height, duration_ms, alt_text, caption, checksum, metadata, status, created_by_user_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9,
    $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
) RETURNING id, tenant_id, asset_type, source, object_id, object_key, external_url, filename, content_type, size_bytes, width, height, duration_ms, alt_text, caption, checksum, metadata, status, created_by_user_id, archived_at, created_at, updated_at;

-- name: GetSocialAsset :one
SELECT id, tenant_id, asset_type, source, object_id, object_key, external_url, filename, content_type, size_bytes, width, height, duration_ms, alt_text, caption, checksum, metadata, status, created_by_user_id, archived_at, created_at, updated_at
FROM engage.social_assets
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListSocialAssets :many
SELECT id, tenant_id, asset_type, source, object_id, object_key, external_url, filename, content_type, size_bytes, width, height, duration_ms, alt_text, caption, checksum, metadata, status, created_by_user_id, archived_at, created_at, updated_at, count(*) OVER()::int AS total_count
FROM engage.social_assets
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND (sqlc.arg(asset_type)::text = '' OR asset_type = sqlc.arg(asset_type))
  AND (
    sqlc.arg(search)::text = ''
    OR lower(coalesce(filename, '')) LIKE sqlc.arg(search)
    OR lower(coalesce(caption, '')) LIKE sqlc.arg(search)
    OR lower(coalesce(alt_text, '')) LIKE sqlc.arg(search)
  )
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: CreateSocialPostVariant :one
INSERT INTO engage.social_post_variants (
    id, tenant_id, post_id, provider, post_format, copy_text, headline, link_url, cta_label,
    hashtags, platform_notes, validation_status, validation_errors, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9,
    $10, $11, $12, $13, $14
)
ON CONFLICT (tenant_id, post_id, provider)
DO UPDATE SET
    post_format = EXCLUDED.post_format,
    copy_text = EXCLUDED.copy_text,
    headline = EXCLUDED.headline,
    link_url = EXCLUDED.link_url,
    cta_label = EXCLUDED.cta_label,
    hashtags = EXCLUDED.hashtags,
    platform_notes = EXCLUDED.platform_notes,
    validation_status = EXCLUDED.validation_status,
    validation_errors = EXCLUDED.validation_errors,
    metadata = EXCLUDED.metadata,
    updated_at = now()
RETURNING id, tenant_id, post_id, provider, post_format, copy_text, headline, link_url, cta_label, hashtags, platform_notes, validation_status, validation_errors, metadata, created_at, updated_at;

-- name: ListSocialPostVariants :many
SELECT id, tenant_id, post_id, provider, post_format, copy_text, headline, link_url, cta_label, hashtags, platform_notes, validation_status, validation_errors, metadata, created_at, updated_at
FROM engage.social_post_variants
WHERE tenant_id = $1 AND post_id = $2
ORDER BY provider ASC;

-- name: AttachSocialPostAsset :one
INSERT INTO engage.social_post_assets (
    id, tenant_id, post_id, variant_id, asset_id, usage, sort_order, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (tenant_id, post_id, COALESCE(variant_id, '00000000-0000-0000-0000-000000000000'::uuid), asset_id, usage)
DO UPDATE SET
    sort_order = EXCLUDED.sort_order,
    metadata = EXCLUDED.metadata
RETURNING id, tenant_id, post_id, variant_id, asset_id, usage, sort_order, metadata, created_at;

-- name: ListSocialPostAssets :many
SELECT spa.id, spa.tenant_id, spa.post_id, spa.variant_id, spa.asset_id, spa.usage, spa.sort_order, spa.metadata, spa.created_at,
       sa.asset_type, sa.source, sa.object_id, sa.object_key, sa.external_url, sa.filename, sa.content_type, sa.size_bytes, sa.width, sa.height, sa.duration_ms, sa.alt_text, sa.caption, sa.status AS asset_status
FROM engage.social_post_assets spa
JOIN engage.social_assets sa ON sa.tenant_id = spa.tenant_id AND sa.id = spa.asset_id
WHERE spa.tenant_id = $1 AND spa.post_id = $2
ORDER BY spa.sort_order ASC, spa.created_at ASC;

-- name: CreateSocialPostApproval :one
INSERT INTO engage.social_post_approvals (
    id, tenant_id, post_id, requested_by_user_id, reviewer_user_id, decision, comment
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING id, tenant_id, post_id, requested_by_user_id, reviewer_user_id, decision, comment, created_at;

-- name: ListSocialPostApprovals :many
SELECT id, tenant_id, post_id, requested_by_user_id, reviewer_user_id, decision, comment, created_at
FROM engage.social_post_approvals
WHERE tenant_id = $1 AND post_id = $2
ORDER BY created_at DESC;

-- name: CreateSocialPublishJob :one
INSERT INTO engage.social_publish_jobs (
    id, tenant_id, post_id, channel_id, provider, mode, status, idempotency_key, scheduled_at, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING id, tenant_id, post_id, channel_id, provider, mode, status, idempotency_key, scheduled_at, attempted_at, completed_at, provider_post_id, published_url, error_code, error_message, metadata, created_at, updated_at;

-- name: ListSocialPublishJobs :many
SELECT id, tenant_id, post_id, channel_id, provider, mode, status, idempotency_key, scheduled_at, attempted_at, completed_at, provider_post_id, published_url, error_code, error_message, metadata, created_at, updated_at
FROM engage.social_publish_jobs
WHERE tenant_id = $1 AND post_id = $2
ORDER BY created_at DESC;
