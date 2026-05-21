CREATE TABLE IF NOT EXISTS engage.leads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    source TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('website', 'landing_page', 'whatsapp', 'email', 'sms', 'manual', 'csv', 'linkedin', 'ads', 'referral', 'event', 'api', 'chatbot', 'marketplace', 'discovery_bot', 'other')),
    source_detail TEXT,
    channel TEXT NOT NULL DEFAULT 'other' CHECK (channel IN ('whatsapp', 'email', 'sms', 'web', 'other')),
    status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'captured', 'qualified', 'unqualified', 'contacted', 'meeting_scheduled', 'converted', 'lost', 'rejected', 'spam', 'archived')),
    stage TEXT NOT NULL DEFAULT 'new',
    name TEXT NOT NULL,
    email TEXT,
    phone TEXT,
    company_name TEXT,
    website TEXT,
    country TEXT,
    city TEXT,
    interest_area TEXT NOT NULL DEFAULT 'unknown' CHECK (interest_area IN ('security', 'automation', 'marketing', 'mixed', 'unknown')),
    message TEXT,
    budget_range TEXT,
    timeline TEXT,
    utm_source TEXT,
    utm_medium TEXT,
    utm_campaign TEXT,
    utm_term TEXT,
    utm_content TEXT,
    referrer_url TEXT,
    landing_page_url TEXT,
    ip_address TEXT,
    user_agent TEXT,
    consent_status TEXT NOT NULL DEFAULT 'unknown' CHECK (consent_status IN ('unknown', 'granted', 'denied', 'not_required')),
    score INTEGER NOT NULL DEFAULT 0 CHECK (score >= 0 AND score <= 100),
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    assigned_to_user_id UUID,
    converted_contact_id UUID REFERENCES engage.contacts(id) ON DELETE SET NULL,
    converted_company_id UUID REFERENCES engage.companies(id) ON DELETE SET NULL,
    converted_deal_id UUID REFERENCES engage.deals(id) ON DELETE SET NULL,
    external_id TEXT,
    evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
    ai_insights JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    rejected_reason TEXT,
    lost_reason TEXT,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_leads_external_idx
    ON engage.leads (tenant_id, source, external_id)
    WHERE external_id IS NOT NULL AND status <> 'archived';
CREATE INDEX IF NOT EXISTS engage_leads_tenant_status_idx
    ON engage.leads (tenant_id, status, updated_at DESC);
CREATE INDEX IF NOT EXISTS engage_leads_source_idx
    ON engage.leads (tenant_id, source, created_at DESC);
CREATE INDEX IF NOT EXISTS engage_leads_email_idx
    ON engage.leads (tenant_id, lower(email))
    WHERE email IS NOT NULL AND status <> 'archived';
CREATE INDEX IF NOT EXISTS engage_leads_phone_idx
    ON engage.leads (tenant_id, phone)
    WHERE phone IS NOT NULL AND status <> 'archived';
CREATE INDEX IF NOT EXISTS engage_leads_search_idx
    ON engage.leads USING GIN (to_tsvector('simple', coalesce(name, '') || ' ' || coalesce(email, '') || ' ' || coalesce(phone, '') || ' ' || coalesce(company_name, '') || ' ' || coalesce(message, '')));

ALTER TABLE engage.leads ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_leads_tenant_isolation ON engage.leads;
CREATE POLICY engage_leads_tenant_isolation ON engage.leads
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');
