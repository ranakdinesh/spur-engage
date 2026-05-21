-- name: CreateCompany :one
INSERT INTO engage.companies (
    id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15
)
RETURNING id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status, archived_at, created_at, updated_at;

-- name: GetCompany :one
SELECT id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status, archived_at, created_at, updated_at
FROM engage.companies
WHERE tenant_id = $1 AND id = $2 AND status = 'active';

-- name: GetCompanyByDomain :one
SELECT id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status, archived_at, created_at, updated_at
FROM engage.companies
WHERE tenant_id = $1 AND lower(domain) = lower($2) AND status = 'active'
LIMIT 1;

-- name: ListCompanies :many
SELECT id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.companies
WHERE tenant_id = @tenant_id
    AND status = 'active'
    AND (@search::text = '%%' OR lower(name) LIKE @search::text OR lower(coalesce(domain, '')) LIKE @search::text OR lower(coalesce(industry, '')) LIKE @search::text)
ORDER BY updated_at DESC
LIMIT @limit_count OFFSET @offset_count;

-- name: UpdateCompany :one
UPDATE engage.companies SET
    name = $3,
    domain = $4,
    website = $5,
    industry = $6,
    size = $7,
    health = $8,
    phone = $9,
    description = $10,
    owner_user_id = $11,
    enrichment = $12,
    tags = $13,
    metadata = $14,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active'
RETURNING id, tenant_id, name, domain, website, industry, size, health, phone, description,
    owner_user_id, enrichment, tags, metadata, status, archived_at, created_at, updated_at;

-- name: ArchiveCompany :execrows
UPDATE engage.companies
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'active';
