-- name: UpsertDefaultPipeline :one
INSERT INTO engage.pipelines (id, tenant_id, name, description, is_default, status)
VALUES ($1, $2, 'Sales Pipeline', $3, true, 'active')
ON CONFLICT ON CONSTRAINT pipelines_tenant_id_name_key
DO UPDATE SET is_default = true, status = 'active', archived_at = NULL, updated_at = now()
RETURNING id, tenant_id, name, description, is_default, status, archived_at, created_at, updated_at;

-- name: UpsertPipelineStage :exec
INSERT INTO engage.pipeline_stages (
    id, tenant_id, pipeline_id, name, stage_order, probability, color, expected_days, stage_type
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9
)
ON CONFLICT (tenant_id, pipeline_id, name)
DO UPDATE SET stage_order = EXCLUDED.stage_order,
    probability = EXCLUDED.probability,
    color = EXCLUDED.color,
    expected_days = EXCLUDED.expected_days,
    stage_type = EXCLUDED.stage_type,
    updated_at = now();

-- name: GetDefaultPipeline :one
SELECT id, tenant_id, name, description, is_default, status, archived_at, created_at, updated_at
FROM engage.pipelines
WHERE tenant_id = $1 AND is_default = true AND status = 'active'
LIMIT 1;

-- name: ListPipelines :many
SELECT id, tenant_id, name, description, is_default, status, archived_at, created_at, updated_at
FROM engage.pipelines
WHERE tenant_id = $1 AND status = 'active'
ORDER BY is_default DESC, created_at ASC;

-- name: ListPipelineStages :many
SELECT id, tenant_id, pipeline_id, name, stage_order, probability, color, expected_days,
    stage_type, automation_ids, created_at, updated_at
FROM engage.pipeline_stages
WHERE tenant_id = $1 AND pipeline_id = $2
ORDER BY stage_order ASC;

-- name: GetPipelineStage :one
SELECT id, tenant_id, pipeline_id, name, stage_order, probability, color, expected_days,
    stage_type, automation_ids, created_at, updated_at
FROM engage.pipeline_stages
WHERE tenant_id = $1 AND id = $2;

-- name: GetFirstOpenStage :one
SELECT id, tenant_id, pipeline_id, name, stage_order, probability, color, expected_days,
    stage_type, automation_ids, created_at, updated_at
FROM engage.pipeline_stages
WHERE tenant_id = $1 AND pipeline_id = $2 AND stage_type = 'open'
ORDER BY stage_order ASC
LIMIT 1;

-- name: CreateDeal :one
INSERT INTO engage.deals (
    id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20
)
RETURNING id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value::float8 AS value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at,
    archived_at, created_at, updated_at;

-- name: InsertDealStageHistory :exec
INSERT INTO engage.deal_stage_history (id, tenant_id, deal_id, from_stage_id, to_stage_id, changed_by_user_id, reason)
VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: GetDeal :one
SELECT id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value::float8 AS value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at,
    archived_at, created_at, updated_at
FROM engage.deals
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListDeals :many
SELECT id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value::float8 AS value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at,
    archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.deals
WHERE tenant_id = @tenant_id
    AND status <> 'archived'
    AND (@search::text = '%%' OR lower(name) LIKE @search::text OR lower(coalesce(source, '')) LIKE @search::text)
ORDER BY updated_at DESC
LIMIT @limit_count OFFSET @offset_count;

-- name: UpdateDeal :one
UPDATE engage.deals SET
    company_id = $3,
    primary_contact_id = $4,
    owner_user_id = $5,
    name = $6,
    description = $7,
    value = $8,
    currency = $9,
    status = $10,
    probability = $11,
    expected_close_date = $12,
    actual_close_date = $13,
    loss_reason = $14,
    source = $15,
    tags = $16,
    custom_fields = $17,
    last_activity_at = coalesce($18, last_activity_at),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value::float8 AS value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at,
    archived_at, created_at, updated_at;

-- name: GetDealStageForUpdate :one
SELECT stage_id
FROM engage.deals
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
FOR UPDATE;

-- name: UpdateDealStage :one
UPDATE engage.deals
SET stage_id = $3, last_activity_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, company_id, primary_contact_id, pipeline_id, stage_id, owner_user_id,
    name, description, value::float8 AS value, currency, status, probability, expected_close_date,
    actual_close_date, loss_reason, source, tags, custom_fields, last_activity_at,
    archived_at, created_at, updated_at;

-- name: ArchiveDeal :execrows
UPDATE engage.deals
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListDealStageHistory :many
SELECT id, tenant_id, deal_id, from_stage_id, to_stage_id, changed_by_user_id, reason, created_at
FROM engage.deal_stage_history
WHERE tenant_id = $1 AND deal_id = $2
ORDER BY created_at DESC;
