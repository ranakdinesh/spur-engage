-- name: UpsertInboxThreadFromMessage :one
INSERT INTO engage.inbox_threads (
    id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, last_message_preview,
    last_message_at, unread_count, metadata
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(channel), sqlc.arg(external_conversation_id),
    sqlc.arg(contact_id), sqlc.arg(company_id), sqlc.arg(deal_id), sqlc.arg(subject),
    sqlc.arg(participant_name), sqlc.arg(participant_address), 'open', 'medium',
    sqlc.arg(last_message_preview), sqlc.arg(last_message_at), sqlc.arg(unread_count), sqlc.arg(metadata)
)
ON CONFLICT (tenant_id, channel, external_conversation_id) WHERE external_conversation_id IS NOT NULL AND status <> 'archived'
DO UPDATE SET
    contact_id = coalesce(EXCLUDED.contact_id, engage.inbox_threads.contact_id),
    company_id = coalesce(EXCLUDED.company_id, engage.inbox_threads.company_id),
    deal_id = coalesce(EXCLUDED.deal_id, engage.inbox_threads.deal_id),
    subject = coalesce(EXCLUDED.subject, engage.inbox_threads.subject),
    participant_name = coalesce(EXCLUDED.participant_name, engage.inbox_threads.participant_name),
    participant_address = EXCLUDED.participant_address,
    status = CASE WHEN engage.inbox_threads.status IN ('resolved', 'closed') THEN 'open' ELSE engage.inbox_threads.status END,
    last_message_preview = EXCLUDED.last_message_preview,
    last_message_at = GREATEST(coalesce(engage.inbox_threads.last_message_at, EXCLUDED.last_message_at), EXCLUDED.last_message_at),
    unread_count = engage.inbox_threads.unread_count + EXCLUDED.unread_count,
    metadata = engage.inbox_threads.metadata || EXCLUDED.metadata,
    updated_at = now()
RETURNING id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, assigned_to_user_id,
    last_message_preview, last_message_at, unread_count, metadata, archived_at, created_at, updated_at;

-- name: InsertInboxMessage :one
INSERT INTO engage.inbox_messages (
    id, tenant_id, thread_id, external_message_id, direction, channel, sender, recipient,
    message_type, text_body, media_url, provider, provider_status, occurred_at, metadata
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(thread_id), sqlc.arg(external_message_id),
    sqlc.arg(direction), sqlc.arg(channel), sqlc.arg(sender), sqlc.arg(recipient),
    sqlc.arg(message_type), sqlc.arg(text_body), sqlc.arg(media_url), sqlc.arg(provider),
    sqlc.arg(provider_status), sqlc.arg(occurred_at), sqlc.arg(metadata)
)
ON CONFLICT (tenant_id, channel, external_message_id) WHERE external_message_id IS NOT NULL
DO UPDATE SET provider_status = coalesce(EXCLUDED.provider_status, engage.inbox_messages.provider_status)
RETURNING id, tenant_id, thread_id, external_message_id, direction, channel, sender, recipient,
    message_type, text_body, media_url, provider, provider_status, occurred_at, metadata, created_at;

-- name: TouchInboxThreadForMessage :one
UPDATE engage.inbox_threads
SET last_message_preview = $3,
    last_message_at = $4,
    status = CASE WHEN status IN ('resolved', 'closed') THEN 'open' ELSE status END,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, assigned_to_user_id,
    last_message_preview, last_message_at, unread_count, metadata, archived_at, created_at, updated_at;

-- name: GetInboxThread :one
SELECT id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, assigned_to_user_id,
    last_message_preview, last_message_at, unread_count, metadata, archived_at, created_at, updated_at
FROM engage.inbox_threads
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';

-- name: ListInboxThreads :many
SELECT id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, assigned_to_user_id,
    last_message_preview, last_message_at, unread_count, metadata, archived_at, created_at, updated_at,
    count(*) OVER()::int AS total_count
FROM engage.inbox_threads
WHERE tenant_id = $1
    AND status <> 'archived'
    AND ($2 = '' OR status = $2)
    AND ($3 = '' OR channel = $3)
    AND ($4 = '%%' OR lower(coalesce(subject, '')) LIKE $4 OR lower(coalesce(participant_name, '')) LIKE $4 OR lower(participant_address) LIKE $4 OR lower(coalesce(last_message_preview, '')) LIKE $4)
ORDER BY last_message_at DESC NULLS LAST, updated_at DESC
LIMIT $5 OFFSET $6;

-- name: ListInboxMessages :many
SELECT id, tenant_id, thread_id, external_message_id, direction, channel, sender, recipient,
    message_type, text_body, media_url, provider, provider_status, occurred_at, metadata, created_at,
    count(*) OVER()::int AS total_count
FROM engage.inbox_messages
WHERE tenant_id = $1 AND thread_id = $2
ORDER BY occurred_at ASC
LIMIT $3 OFFSET $4;

-- name: UpdateInboxThread :one
UPDATE engage.inbox_threads SET
    contact_id = $3,
    company_id = $4,
    deal_id = $5,
    status = $6,
    priority = $7,
    assigned_to_user_id = $8,
    unread_count = $9,
    metadata = $10,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'
RETURNING id, tenant_id, channel, external_conversation_id, contact_id, company_id, deal_id,
    subject, participant_name, participant_address, status, priority, assigned_to_user_id,
    last_message_preview, last_message_at, unread_count, metadata, archived_at, created_at, updated_at;

-- name: ArchiveInboxThread :execrows
UPDATE engage.inbox_threads
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status <> 'archived';
