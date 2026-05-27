DROP POLICY IF EXISTS engage_social_publish_jobs_tenant_isolation ON engage.social_publish_jobs;
DROP POLICY IF EXISTS engage_social_post_approvals_tenant_isolation ON engage.social_post_approvals;
DROP POLICY IF EXISTS engage_social_post_assets_tenant_isolation ON engage.social_post_assets;
DROP POLICY IF EXISTS engage_social_post_variants_tenant_isolation ON engage.social_post_variants;
DROP POLICY IF EXISTS engage_social_assets_tenant_isolation ON engage.social_assets;

DROP TABLE IF EXISTS engage.social_publish_jobs;
DROP TABLE IF EXISTS engage.social_post_approvals;
DROP TABLE IF EXISTS engage.social_post_assets;
DROP TABLE IF EXISTS engage.social_post_variants;
DROP TABLE IF EXISTS engage.social_assets;

DROP INDEX IF EXISTS engage.engage_social_accounts_auth_approval_idx;
DROP INDEX IF EXISTS engage.engage_social_accounts_provider_external_idx;

ALTER TABLE engage.social_accounts
    DROP COLUMN IF EXISTS permissions,
    DROP COLUMN IF EXISTS auth_expires_at,
    DROP COLUMN IF EXISTS approved_by_user_id,
    DROP COLUMN IF EXISTS connected_by_user_id,
    DROP COLUMN IF EXISTS approval_status,
    DROP COLUMN IF EXISTS auth_status,
    DROP COLUMN IF EXISTS external_account_id,
    DROP COLUMN IF EXISTS account_type;
