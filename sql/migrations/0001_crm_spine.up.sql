CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS engage;

CREATE TABLE IF NOT EXISTS engage.schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS engage.companies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    domain TEXT,
    website TEXT,
    industry TEXT,
    size TEXT CHECK (size IS NULL OR size IN ('solo', 'micro', 'small', 'medium', 'large', 'enterprise')),
    health TEXT NOT NULL DEFAULT 'unknown' CHECK (health IN ('unknown', 'excellent', 'good', 'at_risk', 'churning', 'inactive')),
    phone TEXT,
    description TEXT,
    owner_user_id UUID,
    enrichment JSONB NOT NULL DEFAULT '{}'::jsonb,
    tags TEXT[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_companies_tenant_domain_idx
    ON engage.companies (tenant_id, lower(domain))
    WHERE domain IS NOT NULL AND status = 'active';
CREATE INDEX IF NOT EXISTS engage_companies_tenant_status_idx
    ON engage.companies (tenant_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS engage_companies_search_idx
    ON engage.companies USING GIN (to_tsvector('simple', coalesce(name, '') || ' ' || coalesce(domain, '') || ' ' || coalesce(industry, '')));
CREATE INDEX IF NOT EXISTS engage_companies_tags_idx
    ON engage.companies USING GIN (tags);

CREATE TABLE IF NOT EXISTS engage.contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    company_id UUID REFERENCES engage.companies(id) ON DELETE SET NULL,
    first_name TEXT,
    last_name TEXT,
    display_name TEXT NOT NULL,
    email TEXT,
    phone TEXT,
    title TEXT,
    lifecycle_stage TEXT NOT NULL DEFAULT 'lead' CHECK (lifecycle_stage IN ('lead', 'qualified', 'customer', 'vip', 'churned', 'other')),
    source TEXT NOT NULL DEFAULT 'manual',
    owner_user_id UUID,
    language TEXT,
    timezone TEXT,
    tags TEXT[] NOT NULL DEFAULT '{}',
    custom_fields JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_contacted_at TIMESTAMPTZ,
    last_replied_at TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_contacts_tenant_email_idx
    ON engage.contacts (tenant_id, lower(email))
    WHERE email IS NOT NULL AND status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS engage_contacts_tenant_phone_idx
    ON engage.contacts (tenant_id, phone)
    WHERE phone IS NOT NULL AND status = 'active';
CREATE INDEX IF NOT EXISTS engage_contacts_company_idx
    ON engage.contacts (tenant_id, company_id, status)
    WHERE company_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_contacts_lifecycle_idx
    ON engage.contacts (tenant_id, lifecycle_stage, status);
CREATE INDEX IF NOT EXISTS engage_contacts_search_idx
    ON engage.contacts USING GIN (to_tsvector('simple', coalesce(display_name, '') || ' ' || coalesce(email, '') || ' ' || coalesce(phone, '')));
CREATE INDEX IF NOT EXISTS engage_contacts_tags_idx
    ON engage.contacts USING GIN (tags);

CREATE TABLE IF NOT EXISTS engage.pipelines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    is_default BOOLEAN NOT NULL DEFAULT false,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, name)
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_pipelines_default_idx
    ON engage.pipelines (tenant_id)
    WHERE is_default = true AND status = 'active';
CREATE INDEX IF NOT EXISTS engage_pipelines_tenant_status_idx
    ON engage.pipelines (tenant_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS engage.pipeline_stages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    pipeline_id UUID NOT NULL REFERENCES engage.pipelines(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    stage_order INTEGER NOT NULL CHECK (stage_order >= 0),
    probability INTEGER NOT NULL DEFAULT 0 CHECK (probability >= 0 AND probability <= 100),
    color TEXT NOT NULL DEFAULT '#588368',
    expected_days INTEGER NOT NULL DEFAULT 7 CHECK (expected_days >= 0),
    stage_type TEXT NOT NULL DEFAULT 'open' CHECK (stage_type IN ('open', 'won', 'lost')),
    automation_ids UUID[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, pipeline_id, stage_order),
    UNIQUE (tenant_id, pipeline_id, name)
);

CREATE INDEX IF NOT EXISTS engage_pipeline_stages_pipeline_idx
    ON engage.pipeline_stages (tenant_id, pipeline_id, stage_order);

CREATE TABLE IF NOT EXISTS engage.deals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    company_id UUID REFERENCES engage.companies(id) ON DELETE SET NULL,
    primary_contact_id UUID REFERENCES engage.contacts(id) ON DELETE SET NULL,
    pipeline_id UUID NOT NULL REFERENCES engage.pipelines(id) ON DELETE RESTRICT,
    stage_id UUID NOT NULL REFERENCES engage.pipeline_stages(id) ON DELETE RESTRICT,
    owner_user_id UUID,
    name TEXT NOT NULL,
    description TEXT,
    value NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (value >= 0),
    currency TEXT NOT NULL DEFAULT 'INR',
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'won', 'lost', 'archived')),
    probability INTEGER CHECK (probability IS NULL OR (probability >= 0 AND probability <= 100)),
    expected_close_date DATE,
    actual_close_date DATE,
    loss_reason TEXT,
    source TEXT NOT NULL DEFAULT 'manual',
    tags TEXT[] NOT NULL DEFAULT '{}',
    custom_fields JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_activity_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_deals_tenant_status_idx
    ON engage.deals (tenant_id, status, updated_at DESC);
CREATE INDEX IF NOT EXISTS engage_deals_pipeline_stage_idx
    ON engage.deals (tenant_id, pipeline_id, stage_id, status);
CREATE INDEX IF NOT EXISTS engage_deals_owner_idx
    ON engage.deals (tenant_id, owner_user_id, status)
    WHERE owner_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_deals_company_idx
    ON engage.deals (tenant_id, company_id, status)
    WHERE company_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_deals_stale_idx
    ON engage.deals (tenant_id, status, last_activity_at)
    WHERE status = 'open';
CREATE INDEX IF NOT EXISTS engage_deals_tags_idx
    ON engage.deals USING GIN (tags);

CREATE TABLE IF NOT EXISTS engage.deal_contacts (
    tenant_id UUID NOT NULL,
    deal_id UUID NOT NULL REFERENCES engage.deals(id) ON DELETE CASCADE,
    contact_id UUID NOT NULL REFERENCES engage.contacts(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, deal_id, contact_id)
);

CREATE INDEX IF NOT EXISTS engage_deal_contacts_contact_idx
    ON engage.deal_contacts (tenant_id, contact_id);

CREATE TABLE IF NOT EXISTS engage.deal_stage_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    deal_id UUID NOT NULL REFERENCES engage.deals(id) ON DELETE CASCADE,
    from_stage_id UUID REFERENCES engage.pipeline_stages(id) ON DELETE SET NULL,
    to_stage_id UUID NOT NULL REFERENCES engage.pipeline_stages(id) ON DELETE RESTRICT,
    changed_by_user_id UUID,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_deal_stage_history_deal_idx
    ON engage.deal_stage_history (tenant_id, deal_id, created_at DESC);

CREATE TABLE IF NOT EXISTS engage.tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    task_type TEXT NOT NULL DEFAULT 'custom' CHECK (task_type IN ('call', 'email', 'meeting', 'follow_up', 'proposal', 'review', 'custom')),
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed', 'cancelled', 'archived')),
    assigned_to_user_id UUID,
    created_by_user_id UUID,
    company_id UUID REFERENCES engage.companies(id) ON DELETE SET NULL,
    contact_id UUID REFERENCES engage.contacts(id) ON DELETE SET NULL,
    deal_id UUID REFERENCES engage.deals(id) ON DELETE SET NULL,
    parent_task_id UUID REFERENCES engage.tasks(id) ON DELETE SET NULL,
    due_at TIMESTAMPTZ,
    reminder_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    outcome_notes TEXT,
    source TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'automation', 'ai')),
    ai_context JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_tasks_tenant_status_idx
    ON engage.tasks (tenant_id, status, due_at);
CREATE INDEX IF NOT EXISTS engage_tasks_assignee_idx
    ON engage.tasks (tenant_id, assigned_to_user_id, status, due_at)
    WHERE assigned_to_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_tasks_company_idx
    ON engage.tasks (tenant_id, company_id, status)
    WHERE company_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_tasks_contact_idx
    ON engage.tasks (tenant_id, contact_id, status)
    WHERE contact_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_tasks_deal_idx
    ON engage.tasks (tenant_id, deal_id, status)
    WHERE deal_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_tasks_reminder_idx
    ON engage.tasks (tenant_id, reminder_at)
    WHERE reminder_at IS NOT NULL AND status IN ('pending', 'in_progress');

ALTER TABLE engage.companies ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.contacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.pipelines ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.pipeline_stages ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.deals ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.deal_contacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.deal_stage_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.tasks ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_companies_tenant_isolation ON engage.companies;
CREATE POLICY engage_companies_tenant_isolation ON engage.companies
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_contacts_tenant_isolation ON engage.contacts;
CREATE POLICY engage_contacts_tenant_isolation ON engage.contacts
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_pipelines_tenant_isolation ON engage.pipelines;
CREATE POLICY engage_pipelines_tenant_isolation ON engage.pipelines
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_pipeline_stages_tenant_isolation ON engage.pipeline_stages;
CREATE POLICY engage_pipeline_stages_tenant_isolation ON engage.pipeline_stages
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_deals_tenant_isolation ON engage.deals;
CREATE POLICY engage_deals_tenant_isolation ON engage.deals
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_deal_contacts_tenant_isolation ON engage.deal_contacts;
CREATE POLICY engage_deal_contacts_tenant_isolation ON engage.deal_contacts
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_deal_stage_history_tenant_isolation ON engage.deal_stage_history;
CREATE POLICY engage_deal_stage_history_tenant_isolation ON engage.deal_stage_history
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

DROP POLICY IF EXISTS engage_tasks_tenant_isolation ON engage.tasks;
CREATE POLICY engage_tasks_tenant_isolation ON engage.tasks
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');
