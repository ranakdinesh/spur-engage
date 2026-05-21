-- name: UpsertBrandProfile :one
INSERT INTO engage.brand_profiles (
    id, tenant_id, brand_name, legal_name, tagline, description, website_url, logo_url, favicon_url,
    primary_color, secondary_color, accent_color, background_color, text_color, font_family,
    tone_of_voice, audience_summary, value_proposition, cta_style, privacy_policy_url, terms_url,
    contact_email, contact_phone, linkedin_url, facebook_url, instagram_url, x_url, youtube_url,
    whatsapp_number, default_utm_source, default_utm_medium, default_utm_campaign, compliance_footer,
    disallowed_claims, required_disclosures, metadata
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36
)
ON CONFLICT (tenant_id) DO UPDATE SET
    brand_name = EXCLUDED.brand_name,
    legal_name = EXCLUDED.legal_name,
    tagline = EXCLUDED.tagline,
    description = EXCLUDED.description,
    website_url = EXCLUDED.website_url,
    logo_url = EXCLUDED.logo_url,
    favicon_url = EXCLUDED.favicon_url,
    primary_color = EXCLUDED.primary_color,
    secondary_color = EXCLUDED.secondary_color,
    accent_color = EXCLUDED.accent_color,
    background_color = EXCLUDED.background_color,
    text_color = EXCLUDED.text_color,
    font_family = EXCLUDED.font_family,
    tone_of_voice = EXCLUDED.tone_of_voice,
    audience_summary = EXCLUDED.audience_summary,
    value_proposition = EXCLUDED.value_proposition,
    cta_style = EXCLUDED.cta_style,
    privacy_policy_url = EXCLUDED.privacy_policy_url,
    terms_url = EXCLUDED.terms_url,
    contact_email = EXCLUDED.contact_email,
    contact_phone = EXCLUDED.contact_phone,
    linkedin_url = EXCLUDED.linkedin_url,
    facebook_url = EXCLUDED.facebook_url,
    instagram_url = EXCLUDED.instagram_url,
    x_url = EXCLUDED.x_url,
    youtube_url = EXCLUDED.youtube_url,
    whatsapp_number = EXCLUDED.whatsapp_number,
    default_utm_source = EXCLUDED.default_utm_source,
    default_utm_medium = EXCLUDED.default_utm_medium,
    default_utm_campaign = EXCLUDED.default_utm_campaign,
    compliance_footer = EXCLUDED.compliance_footer,
    disallowed_claims = EXCLUDED.disallowed_claims,
    required_disclosures = EXCLUDED.required_disclosures,
    metadata = EXCLUDED.metadata,
    updated_at = now()
RETURNING id, tenant_id, brand_name, legal_name, tagline, description, website_url, logo_url, favicon_url,
    primary_color, secondary_color, accent_color, background_color, text_color, font_family,
    tone_of_voice, audience_summary, value_proposition, cta_style, privacy_policy_url, terms_url,
    contact_email, contact_phone, linkedin_url, facebook_url, instagram_url, x_url, youtube_url,
    whatsapp_number, default_utm_source, default_utm_medium, default_utm_campaign, compliance_footer,
    disallowed_claims, required_disclosures, metadata, created_at, updated_at;

-- name: GetBrandProfile :one
SELECT id, tenant_id, brand_name, legal_name, tagline, description, website_url, logo_url, favicon_url,
    primary_color, secondary_color, accent_color, background_color, text_color, font_family,
    tone_of_voice, audience_summary, value_proposition, cta_style, privacy_policy_url, terms_url,
    contact_email, contact_phone, linkedin_url, facebook_url, instagram_url, x_url, youtube_url,
    whatsapp_number, default_utm_source, default_utm_medium, default_utm_campaign, compliance_footer,
    disallowed_claims, required_disclosures, metadata, created_at, updated_at
FROM engage.brand_profiles
WHERE tenant_id = $1;
