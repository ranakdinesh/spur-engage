ALTER TABLE engage.social_accounts
    ADD COLUMN IF NOT EXISTS account_type TEXT NOT NULL DEFAULT 'company_page'
        CHECK (account_type IN ('company_page', 'personal_profile', 'creator_account', 'ad_account', 'group', 'other')),
    ADD COLUMN IF NOT EXISTS external_account_id TEXT,
    ADD COLUMN IF NOT EXISTS auth_status TEXT NOT NULL DEFAULT 'manual'
        CHECK (auth_status IN ('manual', 'pending', 'connected', 'expired', 'revoked', 'failed')),
    ADD COLUMN IF NOT EXISTS approval_status TEXT NOT NULL DEFAULT 'requested'
        CHECK (approval_status IN ('requested', 'approved', 'rejected')),
    ADD COLUMN IF NOT EXISTS connected_by_user_id UUID,
    ADD COLUMN IF NOT EXISTS approved_by_user_id UUID,
    ADD COLUMN IF NOT EXISTS auth_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS permissions TEXT[] NOT NULL DEFAULT '{}';

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_accounts_provider_external_idx
    ON engage.social_accounts (tenant_id, provider, external_account_id)
    WHERE external_account_id IS NOT NULL AND status <> 'archived';

CREATE INDEX IF NOT EXISTS engage_social_accounts_auth_approval_idx
    ON engage.social_accounts (tenant_id, auth_status, approval_status, updated_at DESC);

CREATE TABLE IF NOT EXISTS engage.social_assets (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    asset_type TEXT NOT NULL CHECK (asset_type IN ('image', 'video', 'audio', 'document', 'thumbnail', 'subtitle', 'external_url')),
    source TEXT NOT NULL DEFAULT 'upload' CHECK (source IN ('upload', 'storage', 'external_url', 'generated')),
    object_id UUID,
    object_key TEXT,
    external_url TEXT,
    filename TEXT,
    content_type TEXT,
    size_bytes BIGINT NOT NULL DEFAULT 0 CHECK (size_bytes >= 0),
    width INT,
    height INT,
    duration_ms INT,
    alt_text TEXT,
    caption TEXT,
    checksum TEXT,
    metadata JSONB NOT NULL DEFAULT '{}',
    status TEXT NOT NULL DEFAULT 'ready' CHECK (status IN ('processing', 'ready', 'failed', 'archived')),
    created_by_user_id UUID,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (object_id IS NOT NULL OR object_key IS NOT NULL OR external_url IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS engage_social_assets_tenant_type_idx
    ON engage.social_assets (tenant_id, asset_type, created_at DESC)
    WHERE status <> 'archived';

CREATE TABLE IF NOT EXISTS engage.social_post_variants (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    post_id UUID NOT NULL REFERENCES engage.social_posts(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (provider IN ('facebook', 'instagram', 'linkedin', 'x', 'youtube', 'other')),
    post_format TEXT NOT NULL DEFAULT 'single_image'
        CHECK (post_format IN ('text_link', 'single_image', 'carousel', 'video', 'reel', 'story', 'document', 'audio')),
    copy_text TEXT NOT NULL,
    headline TEXT,
    link_url TEXT,
    cta_label TEXT,
    hashtags TEXT[] NOT NULL DEFAULT '{}',
    platform_notes TEXT,
    validation_status TEXT NOT NULL DEFAULT 'not_checked'
        CHECK (validation_status IN ('not_checked', 'valid', 'warning', 'blocked')),
    validation_errors JSONB NOT NULL DEFAULT '[]',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_post_variants_post_provider_idx
    ON engage.social_post_variants (tenant_id, post_id, provider);

CREATE TABLE IF NOT EXISTS engage.social_post_assets (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    post_id UUID NOT NULL REFERENCES engage.social_posts(id) ON DELETE CASCADE,
    variant_id UUID REFERENCES engage.social_post_variants(id) ON DELETE CASCADE,
    asset_id UUID NOT NULL REFERENCES engage.social_assets(id) ON DELETE RESTRICT,
    usage TEXT NOT NULL DEFAULT 'primary' CHECK (usage IN ('primary', 'carousel_item', 'thumbnail', 'subtitle', 'attachment')),
    sort_order INT NOT NULL DEFAULT 0,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_post_assets_unique_idx
    ON engage.social_post_assets (tenant_id, post_id, COALESCE(variant_id, '00000000-0000-0000-0000-000000000000'::uuid), asset_id, usage);

CREATE INDEX IF NOT EXISTS engage_social_post_assets_post_idx
    ON engage.social_post_assets (tenant_id, post_id, sort_order);

CREATE TABLE IF NOT EXISTS engage.social_post_approvals (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    post_id UUID NOT NULL REFERENCES engage.social_posts(id) ON DELETE CASCADE,
    requested_by_user_id UUID,
    reviewer_user_id UUID,
    decision TEXT NOT NULL CHECK (decision IN ('requested', 'approved', 'rejected', 'changes_requested')),
    comment TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_social_post_approvals_post_idx
    ON engage.social_post_approvals (tenant_id, post_id, created_at DESC);

CREATE TABLE IF NOT EXISTS engage.social_publish_jobs (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    post_id UUID NOT NULL REFERENCES engage.social_posts(id) ON DELETE CASCADE,
    channel_id UUID NOT NULL REFERENCES engage.social_post_channels(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (provider IN ('facebook', 'instagram', 'linkedin', 'x', 'youtube', 'other')),
    mode TEXT NOT NULL DEFAULT 'dry_run' CHECK (mode IN ('dry_run', 'manual', 'provider_api')),
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
    idempotency_key TEXT,
    scheduled_at TIMESTAMPTZ,
    attempted_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    provider_post_id TEXT,
    published_url TEXT,
    error_code TEXT,
    error_message TEXT,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_social_publish_jobs_idempotency_idx
    ON engage.social_publish_jobs (tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS engage_social_publish_jobs_queue_idx
    ON engage.social_publish_jobs (tenant_id, status, scheduled_at NULLS FIRST, created_at)
    WHERE status IN ('queued', 'running');

ALTER TABLE engage.social_assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_post_variants ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_post_assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_post_approvals ENABLE ROW LEVEL SECURITY;
ALTER TABLE engage.social_publish_jobs ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_social_assets_tenant_isolation ON engage.social_assets;
CREATE POLICY engage_social_assets_tenant_isolation ON engage.social_assets
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_post_variants_tenant_isolation ON engage.social_post_variants;
CREATE POLICY engage_social_post_variants_tenant_isolation ON engage.social_post_variants
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_post_assets_tenant_isolation ON engage.social_post_assets;
CREATE POLICY engage_social_post_assets_tenant_isolation ON engage.social_post_assets
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_post_approvals_tenant_isolation ON engage.social_post_approvals;
CREATE POLICY engage_social_post_approvals_tenant_isolation ON engage.social_post_approvals
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

DROP POLICY IF EXISTS engage_social_publish_jobs_tenant_isolation ON engage.social_publish_jobs;
CREATE POLICY engage_social_publish_jobs_tenant_isolation ON engage.social_publish_jobs
    USING (tenant_id = current_setting('app.tenant_id')::uuid);
