DROP POLICY IF EXISTS engage_social_content_briefs_tenant_isolation ON engage.social_content_briefs;

ALTER TABLE engage.social_content_briefs
    DROP CONSTRAINT IF EXISTS social_content_briefs_converted_post_fk;

DROP INDEX IF EXISTS engage.engage_social_posts_brief_idx;

ALTER TABLE engage.social_posts
    DROP COLUMN IF EXISTS content_brief_id;

DROP INDEX IF EXISTS engage.engage_social_content_briefs_campaign_idx;
DROP INDEX IF EXISTS engage.engage_social_content_briefs_tenant_status_idx;

DROP TABLE IF EXISTS engage.social_content_briefs;
