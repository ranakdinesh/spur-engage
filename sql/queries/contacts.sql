-- name: CreateContact :one
INSERT INTO engage.contacts (
    id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields, status
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17
)
RETURNING id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields,
    last_contacted_at, last_replied_at, status, archived_at, created_at, updated_at;

-- name: GetContact :one
SELECT id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields,
    last_contacted_at, last_replied_at, status, archived_at, created_at, updated_at
FROM engage.contacts
WHERE tenant_id = $1 AND id = $2 AND status = 'active';

-- name: FindContactByIdentity :one
SELECT id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields,
    last_contacted_at, last_replied_at, status, archived_at, created_at, updated_at
FROM engage.contacts
WHERE tenant_id = @tenant_id
    AND status = 'active'
    AND (
        (sqlc.narg('email')::text IS NOT NULL AND lower(email) = lower(sqlc.narg('email')::text))
        OR (sqlc.narg('phone')::text IS NOT NULL AND phone = sqlc.narg('phone')::text)
    )
ORDER BY updated_at DESC
LIMIT 1;

-- name: ListContacts :many
SELECT id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields,
    last_contacted_at, last_replied_at, status, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.contacts
WHERE tenant_id = @tenant_id
    AND status = 'active'
    AND (@search::text = '%%' OR lower(display_name) LIKE @search::text OR lower(coalesce(email, '')) LIKE @search::text OR coalesce(phone, '') LIKE @search::text)
ORDER BY updated_at DESC
LIMIT @limit_count OFFSET @offset_count;

-- name: UpdateContact :one
UPDATE engage.contacts SET
    company_id = $3,
    first_name = $4,
    last_name = $5,
    display_name = $6,
    email = $7,
    phone = $8,
    title = $9,
    lifecycle_stage = $10,
    source = $11,
    owner_user_id = $12,
    language = $13,
    timezone = $14,
    tags = $15,
    custom_fields = $16,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active'
RETURNING id, tenant_id, company_id, first_name, last_name, display_name, email, phone, title,
    lifecycle_stage, source, owner_user_id, language, timezone, tags, custom_fields,
    last_contacted_at, last_replied_at, status, archived_at, created_at, updated_at;

-- name: ArchiveContact :execrows
UPDATE engage.contacts
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active';
