CREATE TABLE IF NOT EXISTS engage.social_content_briefs (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    pillar_id UUID REFERENCES engage.social_content_pillars(id) ON DELETE SET NULL,
    created_by_user_id UUID,
    converted_post_id UUID,
    title TEXT NOT NULL,
    campaign_name TEXT,
    objective TEXT NOT NULL DEFAULT 'awareness',
    creation_mode TEXT NOT NULL DEFAULT 'manual_upload'
        CHECK (creation_mode IN ('manual_upload', 'ai_assisted', 'card_template')),
    content_format TEXT NOT NULL DEFAULT 'single_image'
        CHECK (content_format IN ('text_link', 'single_image', 'carousel', 'video', 'reel', 'story', 'document', 'audio')),
    audience TEXT,
    offer TEXT,
    topic TEXT NOT NULL,
    key_message TEXT,
    cta TEXT,
    creative_direction TEXT,
    visual_prompt TEXT,
    copy_prompt TEXT,
    brand_snapshot JSONB NOT NULL DEFAULT '{}',
    ai_master_prompt TEXT,
    ai_task_prompt TEXT,
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'ready', 'converted', 'archived')),
    metadata JSONB NOT NULL DEFAULT '{}',
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_social_content_briefs_tenant_status_idx
    ON engage.social_content_briefs (tenant_id, status, updated_at DESC)
    WHERE status <> 'archived';

CREATE INDEX IF NOT EXISTS engage_social_content_briefs_campaign_idx
    ON engage.social_content_briefs (tenant_id, campaign_name, updated_at DESC)
    WHERE status <> 'archived';

ALTER TABLE engage.social_posts
    ADD COLUMN IF NOT EXISTS content_brief_id UUID REFERENCES engage.social_content_briefs(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS engage_social_posts_brief_idx
    ON engage.social_posts (tenant_id, content_brief_id)
    WHERE content_brief_id IS NOT NULL AND status <> 'archived';

ALTER TABLE engage.social_content_briefs
    ADD CONSTRAINT social_content_briefs_converted_post_fk
    FOREIGN KEY (converted_post_id) REFERENCES engage.social_posts(id) ON DELETE SET NULL;

ALTER TABLE engage.social_content_briefs ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_social_content_briefs_tenant_isolation ON engage.social_content_briefs;
CREATE POLICY engage_social_content_briefs_tenant_isolation ON engage.social_content_briefs
    USING (tenant_id = current_setting('app.tenant_id')::uuid);
