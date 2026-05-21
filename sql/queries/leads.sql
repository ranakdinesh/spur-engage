-- name: CreateLead :one
INSERT INTO engage.leads (
    id, tenant_id, source, source_detail, channel, status, stage, name, email, phone,
    company_name, website, country, city, interest_area, message, budget_range, timeline,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content, referrer_url, landing_page_url,
    ip_address, user_agent, consent_status, score, priority, assigned_to_user_id, external_id,
    evidence, ai_insights, metadata, rejected_reason, lost_reason
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37
)
RETURNING id, tenant_id, source, source_detail, channel, status, stage, name, email, phone,
    company_name, website, country, city, interest_area, message, budget_range, timeline,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content, referrer_url, landing_page_url,
    ip_address, user_agent, consent_status, score, priority, assigned_to_user_id,
    converted_contact_id, converted_company_id, converted_deal_id, external_id, evidence,
    ai_insights, metadata, rejected_reason, lost_reason, archived_at, created_at, updated_at;

-- name: GetLead :one
SELECT id, tenant_id, source, source_detail, channel, status, stage, name, email, phone,
    company_name, website, country, city, interest_area, message, budget_range, timeline,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content, referrer_url, landing_page_url,
    ip_address, user_agent, consent_status, score, priority, assigned_to_user_id,
    converted_contact_id, converted_company_id, converted_deal_id, external_id, evidence,
    ai_insights, metadata, rejected_reason, lost_reason, archived_at, created_at, updated_at
FROM engage.leads
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListLeads :many
SELECT id, tenant_id, source, source_detail, channel, status, stage, name, email, phone,
    company_name, website, country, city, interest_area, message, budget_range, timeline,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content, referrer_url, landing_page_url,
    ip_address, user_agent, consent_status, score, priority, assigned_to_user_id,
    converted_contact_id, converted_company_id, converted_deal_id, external_id, evidence,
    ai_insights, metadata, rejected_reason, lost_reason, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.leads
WHERE tenant_id = @tenant_id
    AND status <> 'archived'
    AND (@status::text = '' OR status = @status::text)
    AND (@source::text = '' OR source = @source::text)
    AND (@search::text = '%%' OR lower(name) LIKE @search::text OR lower(coalesce(email, '')) LIKE @search::text OR coalesce(phone, '') LIKE @search::text OR lower(coalesce(company_name, '')) LIKE @search::text OR lower(coalesce(message, '')) LIKE @search::text)
ORDER BY updated_at DESC
LIMIT @limit_count OFFSET @offset_count;

-- name: UpdateLead :one
UPDATE engage.leads SET
    source_detail = $3,
    channel = $4,
    status = $5,
    stage = $6,
    name = $7,
    email = $8,
    phone = $9,
    company_name = $10,
    website = $11,
    country = $12,
    city = $13,
    interest_area = $14,
    message = $15,
    budget_range = $16,
    timeline = $17,
    consent_status = $18,
    score = $19,
    priority = $20,
    assigned_to_user_id = $21,
    converted_contact_id = $22,
    converted_company_id = $23,
    converted_deal_id = $24,
    evidence = $25,
    ai_insights = $26,
    metadata = $27,
    rejected_reason = $28,
    lost_reason = $29,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, source, source_detail, channel, status, stage, name, email, phone,
    company_name, website, country, city, interest_area, message, budget_range, timeline,
    utm_source, utm_medium, utm_campaign, utm_term, utm_content, referrer_url, landing_page_url,
    ip_address, user_agent, consent_status, score, priority, assigned_to_user_id,
    converted_contact_id, converted_company_id, converted_deal_id, external_id, evidence,
    ai_insights, metadata, rejected_reason, lost_reason, archived_at, created_at, updated_at;

-- name: ArchiveLead :execrows
UPDATE engage.leads
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: CountLeadsByCaptureFormSince :one
SELECT count(*)::int
FROM engage.leads
WHERE tenant_id = $1
    AND metadata->>'capture_form_key' = @form_key::text
    AND created_at >= @since::timestamptz
    AND archived_at IS NULL;
