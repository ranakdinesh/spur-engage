-- name: CreateSocialContentBrief :one
INSERT INTO engage.social_content_briefs (
    id, tenant_id, pillar_id, created_by_user_id, title, campaign_name, objective, creation_mode,
    content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt,
    copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13, $14, $15, $16,
    $17, $18, $19, $20, $21, $22
) RETURNING id, tenant_id, pillar_id, created_by_user_id, converted_post_id, title, campaign_name, objective, creation_mode, content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt, copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata, archived_at, created_at, updated_at;

-- name: GetSocialContentBrief :one
SELECT id, tenant_id, pillar_id, created_by_user_id, converted_post_id, title, campaign_name, objective, creation_mode, content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt, copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata, archived_at, created_at, updated_at
FROM engage.social_content_briefs
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListSocialContentBriefs :many
SELECT id, tenant_id, pillar_id, created_by_user_id, converted_post_id, title, campaign_name, objective, creation_mode, content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt, copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata, archived_at, created_at, updated_at, count(*) OVER()::int AS total_count
FROM engage.social_content_briefs
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status <> 'archived'
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status))
  AND (
    sqlc.arg(search)::text = ''
    OR lower(title) LIKE sqlc.arg(search)
    OR lower(coalesce(campaign_name, '')) LIKE sqlc.arg(search)
    OR lower(topic) LIKE sqlc.arg(search)
    OR lower(coalesce(audience, '')) LIKE sqlc.arg(search)
  )
ORDER BY updated_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: UpdateSocialContentBrief :one
UPDATE engage.social_content_briefs SET
    pillar_id = $3,
    created_by_user_id = $4,
    title = $5,
    campaign_name = $6,
    objective = $7,
    creation_mode = $8,
    content_format = $9,
    audience = $10,
    offer = $11,
    topic = $12,
    key_message = $13,
    cta = $14,
    creative_direction = $15,
    visual_prompt = $16,
    copy_prompt = $17,
    brand_snapshot = $18,
    ai_master_prompt = $19,
    ai_task_prompt = $20,
    status = $21,
    metadata = $22,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, pillar_id, created_by_user_id, converted_post_id, title, campaign_name, objective, creation_mode, content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt, copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata, archived_at, created_at, updated_at;

-- name: MarkSocialContentBriefConverted :one
UPDATE engage.social_content_briefs
SET converted_post_id = $3,
    status = 'converted',
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, pillar_id, created_by_user_id, converted_post_id, title, campaign_name, objective, creation_mode, content_format, audience, offer, topic, key_message, cta, creative_direction, visual_prompt, copy_prompt, brand_snapshot, ai_master_prompt, ai_task_prompt, status, metadata, archived_at, created_at, updated_at;

-- name: ArchiveSocialContentBrief :execrows
UPDATE engage.social_content_briefs
SET status = 'archived',
    archived_at = now(),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';
