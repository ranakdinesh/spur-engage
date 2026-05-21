CREATE TABLE IF NOT EXISTS engage.lead_capture_forms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    form_key TEXT NOT NULL UNIQUE,
    default_source TEXT NOT NULL DEFAULT 'website' CHECK (default_source IN ('website', 'landing_page', 'whatsapp', 'email', 'sms', 'manual', 'csv', 'linkedin', 'ads', 'referral', 'event', 'api', 'chatbot', 'marketplace', 'discovery_bot', 'other')),
    default_channel TEXT NOT NULL DEFAULT 'web' CHECK (default_channel IN ('whatsapp', 'email', 'sms', 'web', 'other')),
    allowed_origins TEXT[] NOT NULL DEFAULT '{}',
    require_consent BOOLEAN NOT NULL DEFAULT true,
    captcha_enabled BOOLEAN NOT NULL DEFAULT false,
    daily_limit INTEGER NOT NULL DEFAULT 100 CHECK (daily_limit > 0),
    notify_user_id UUID,
    auto_assign_user_id UUID,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_lead_capture_forms_tenant_idx
    ON engage.lead_capture_forms (tenant_id, status, created_at DESC);

ALTER TABLE engage.lead_capture_forms ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_lead_capture_forms_tenant_isolation ON engage.lead_capture_forms;
CREATE POLICY engage_lead_capture_forms_tenant_isolation ON engage.lead_capture_forms
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');
