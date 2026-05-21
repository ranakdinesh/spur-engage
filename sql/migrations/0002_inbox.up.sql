CREATE TABLE IF NOT EXISTS engage.inbox_threads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    channel TEXT NOT NULL CHECK (channel IN ('whatsapp', 'email', 'sms', 'web', 'other')),
    external_conversation_id TEXT,
    contact_id UUID REFERENCES engage.contacts(id) ON DELETE SET NULL,
    company_id UUID REFERENCES engage.companies(id) ON DELETE SET NULL,
    deal_id UUID REFERENCES engage.deals(id) ON DELETE SET NULL,
    subject TEXT,
    participant_name TEXT,
    participant_address TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'pending', 'resolved', 'closed', 'archived')),
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    assigned_to_user_id UUID,
    last_message_preview TEXT,
    last_message_at TIMESTAMPTZ,
    unread_count INTEGER NOT NULL DEFAULT 0 CHECK (unread_count >= 0),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_inbox_threads_external_idx
    ON engage.inbox_threads (tenant_id, channel, external_conversation_id)
    WHERE external_conversation_id IS NOT NULL AND status <> 'archived';
CREATE INDEX IF NOT EXISTS engage_inbox_threads_tenant_status_idx
    ON engage.inbox_threads (tenant_id, status, last_message_at DESC);
CREATE INDEX IF NOT EXISTS engage_inbox_threads_contact_idx
    ON engage.inbox_threads (tenant_id, contact_id, status)
    WHERE contact_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS engage.inbox_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    thread_id UUID NOT NULL REFERENCES engage.inbox_threads(id) ON DELETE CASCADE,
    external_message_id TEXT,
    direction TEXT NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    channel TEXT NOT NULL CHECK (channel IN ('whatsapp', 'email', 'sms', 'web', 'other')),
    sender TEXT,
    recipient TEXT,
    message_type TEXT NOT NULL DEFAULT 'text',
    text_body TEXT,
    media_url TEXT,
    provider TEXT,
    provider_status TEXT,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_inbox_messages_external_idx
    ON engage.inbox_messages (tenant_id, channel, external_message_id)
    WHERE external_message_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_inbox_messages_thread_idx
    ON engage.inbox_messages (tenant_id, thread_id, occurred_at DESC);

ALTER TABLE engage.inbox_threads ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.inbox_messages ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_inbox_threads_tenant_isolation ON engage.inbox_threads;
CREATE POLICY engage_inbox_threads_tenant_isolation ON engage.inbox_threads
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_inbox_messages_tenant_isolation ON engage.inbox_messages;
CREATE POLICY engage_inbox_messages_tenant_isolation ON engage.inbox_messages
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');
