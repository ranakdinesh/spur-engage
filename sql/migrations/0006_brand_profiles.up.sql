CREATE TABLE IF NOT EXISTS engage.brand_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE,
    brand_name TEXT NOT NULL,
    legal_name TEXT,
    tagline TEXT,
    description TEXT,
    website_url TEXT,
    logo_url TEXT,
    favicon_url TEXT,
    primary_color TEXT NOT NULL DEFAULT '#162531',
    secondary_color TEXT NOT NULL DEFAULT '#588368',
    accent_color TEXT NOT NULL DEFAULT '#f25a29',
    background_color TEXT NOT NULL DEFAULT '#f9f9ff',
    text_color TEXT NOT NULL DEFAULT '#111c2d',
    font_family TEXT,
    tone_of_voice TEXT,
    audience_summary TEXT,
    value_proposition TEXT,
    cta_style TEXT,
    privacy_policy_url TEXT,
    terms_url TEXT,
    contact_email TEXT,
    contact_phone TEXT,
    linkedin_url TEXT,
    facebook_url TEXT,
    instagram_url TEXT,
    x_url TEXT,
    youtube_url TEXT,
    whatsapp_number TEXT,
    default_utm_source TEXT,
    default_utm_medium TEXT,
    default_utm_campaign TEXT,
    compliance_footer TEXT,
    disallowed_claims TEXT[] NOT NULL DEFAULT '{}',
    required_disclosures TEXT[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS engage_brand_profiles_tenant_idx
    ON engage.brand_profiles (tenant_id);

ALTER TABLE engage.brand_profiles ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_brand_profiles_tenant_isolation ON engage.brand_profiles;
CREATE POLICY engage_brand_profiles_tenant_isolation ON engage.brand_profiles
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');
