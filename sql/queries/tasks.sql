-- name: CreateTask :one
INSERT INTO engage.tasks (
    id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at,
    reminder_at, completed_at, outcome_notes, source, ai_context, metadata
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20
)
RETURNING id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at;

-- name: GetTask :one
SELECT id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at
FROM engage.tasks
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: GetOpenFollowUpTaskByLeadID :one
SELECT id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at
FROM engage.tasks
WHERE tenant_id = sqlc.arg(tenant_id)
    AND task_type = 'follow_up'
    AND source = 'automation'
    AND status <> 'archived'
    AND metadata->>'lead_id' = sqlc.arg(lead_id)::text
ORDER BY created_at DESC
LIMIT 1;

-- name: GetOpenAutomationTaskByLeadStage :one
SELECT id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at
FROM engage.tasks
WHERE tenant_id = sqlc.arg(tenant_id)
    AND source = 'automation'
    AND status <> 'archived'
    AND metadata->>'lead_id' = sqlc.arg(lead_id)::text
    AND metadata->>'automation_stage' = sqlc.arg(automation_stage)::text
ORDER BY created_at DESC
LIMIT 1;

-- name: ListTasks :many
SELECT id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.tasks
WHERE tenant_id = $1
    AND status <> 'archived'
    AND ($2 = '' OR status = $2)
    AND ($3 = '%%' OR lower(title) LIKE $3 OR lower(coalesce(description, '')) LIKE $3)
    AND (
        $6 = ''
        OR ($6 = 'overdue' AND status IN ('pending', 'in_progress') AND due_at IS NOT NULL AND due_at < now())
        OR ($6 = 'today' AND status IN ('pending', 'in_progress') AND due_at >= date_trunc('day', now()) AND due_at < date_trunc('day', now()) + interval '1 day')
        OR ($6 = 'upcoming' AND status IN ('pending', 'in_progress') AND due_at >= now())
        OR ($6 = 'none' AND due_at IS NULL)
    )
ORDER BY
    CASE priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
    due_at ASC NULLS LAST,
    updated_at DESC
LIMIT $4 OFFSET $5;

-- name: UpdateTask :one
UPDATE engage.tasks SET
    title = $3,
    description = $4,
    task_type = $5,
    priority = $6,
    status = $7,
    assigned_to_user_id = $8,
    created_by_user_id = $9,
    company_id = $10,
    contact_id = $11,
    deal_id = $12,
    parent_task_id = $13,
    due_at = $14,
    reminder_at = $15,
    completed_at = $16,
    outcome_notes = $17,
    source = $18,
    ai_context = $19,
    metadata = $20,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, title, description, task_type, priority, status, assigned_to_user_id,
    created_by_user_id, company_id, contact_id, deal_id, parent_task_id, due_at, reminder_at,
    completed_at, outcome_notes, source, ai_context, metadata, archived_at, created_at, updated_at;

-- name: ArchiveTask :execrows
UPDATE engage.tasks
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';
