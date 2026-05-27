CREATE TABLE IF NOT EXISTS engage.social_accounts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    provider TEXT NOT NULL CHECK (provider IN ('facebook', 'instagram', 'linkedin', 'x', 'youtube', 'other')),
    handle TEXT NOT NULL,
    display_name TEXT NOT NULL,
    profile_url TEXT,
    status TEXT NOT NULL CHECK (status IN ('manual', 'connected', 'disconnected', 'archived')),
    connection_mode TEXT NOT NULL DEFAULT 'manual' CHECK (connection_mode IN ('manual', 'sandbox', 'oauth')),
    capabilities TEXT[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    last_synced_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_accounts_tenant_provider_handle_idx
    ON engage.social_accounts (tenant_id, provider, lower(handle))
    WHERE status <> 'archived';

CREATE INDEX IF NOT EXISTS engage_social_accounts_tenant_status_idx
    ON engage.social_accounts (tenant_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS engage.social_content_pillars (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    color TEXT,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_content_pillars_tenant_name_idx
    ON engage.social_content_pillars (tenant_id, lower(name))
    WHERE status <> 'archived';

CREATE INDEX IF NOT EXISTS engage_social_content_pillars_tenant_status_idx
    ON engage.social_content_pillars (tenant_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS engage.social_posts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    pillar_id UUID REFERENCES engage.social_content_pillars(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    objective TEXT NOT NULL DEFAULT 'awareness',
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'review', 'approved', 'scheduled', 'published', 'failed', 'cancelled', 'archived')),
    approval_status TEXT NOT NULL DEFAULT 'draft' CHECK (approval_status IN ('draft', 'pending', 'approved', 'rejected')),
    publish_status TEXT NOT NULL DEFAULT 'not_ready' CHECK (publish_status IN ('not_ready', 'ready', 'scheduled', 'published', 'failed', 'cancelled')),
    scheduled_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    published_url TEXT,
    owner_user_id UUID,
    approved_by_user_id UUID,
    approved_at TIMESTAMPTZ,
    compliance_notes TEXT,
    utm_source TEXT,
    utm_medium TEXT,
    utm_campaign TEXT,
    metadata JSONB NOT NULL DEFAULT '{}',
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_social_posts_tenant_status_idx
    ON engage.social_posts (tenant_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS engage_social_posts_tenant_calendar_idx
    ON engage.social_posts (tenant_id, scheduled_at, status)
    WHERE status <> 'archived';

CREATE TABLE IF NOT EXISTS engage.social_post_channels (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    post_id UUID NOT NULL REFERENCES engage.social_posts(id) ON DELETE CASCADE,
    social_account_id UUID NOT NULL REFERENCES engage.social_accounts(id) ON DELETE RESTRICT,
    provider TEXT NOT NULL CHECK (provider IN ('facebook', 'instagram', 'linkedin', 'x', 'youtube', 'other')),
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'published', 'failed', 'cancelled')),
    provider_post_id TEXT,
    published_url TEXT,
    scheduled_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    metrics JSONB NOT NULL DEFAULT '{}',
    last_metrics_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_post_channels_post_account_idx
    ON engage.social_post_channels (tenant_id, post_id, social_account_id);

CREATE INDEX IF NOT EXISTS engage_social_post_channels_tenant_status_idx
    ON engage.social_post_channels (tenant_id, status, updated_at DESC);

ALTER TABLE engage.social_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_content_pillars ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_post_channels ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_social_accounts_tenant_isolation ON engage.social_accounts;
CREATE POLICY engage_social_accounts_tenant_isolation ON engage.social_accounts
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_content_pillars_tenant_isolation ON engage.social_content_pillars;
CREATE POLICY engage_social_content_pillars_tenant_isolation ON engage.social_content_pillars
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_posts_tenant_isolation ON engage.social_posts;
CREATE POLICY engage_social_posts_tenant_isolation ON engage.social_posts
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_post_channels_tenant_isolation ON engage.social_post_channels;
CREATE POLICY engage_social_post_channels_tenant_isolation ON engage.social_post_channels
    USING (tenant_id = current_setting('app.tenant_id')::uuid);
