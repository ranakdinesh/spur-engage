package domain

import (
	"time"

	"github.com/google/uuid"
)

type BrandProfile struct {
	ID                  uuid.UUID      `json:"id"`
	TenantID            uuid.UUID      `json:"tenant_id"`
	BrandName           string         `json:"brand_name"`
	LegalName           *string        `json:"legal_name,omitempty"`
	Tagline             *string        `json:"tagline,omitempty"`
	Description         *string        `json:"description,omitempty"`
	WebsiteURL          *string        `json:"website_url,omitempty"`
	LogoURL             *string        `json:"logo_url,omitempty"`
	FaviconURL          *string        `json:"favicon_url,omitempty"`
	PrimaryColor        string         `json:"primary_color"`
	SecondaryColor      string         `json:"secondary_color"`
	AccentColor         string         `json:"accent_color"`
	BackgroundColor     string         `json:"background_color"`
	TextColor           string         `json:"text_color"`
	FontFamily          *string        `json:"font_family,omitempty"`
	ToneOfVoice         *string        `json:"tone_of_voice,omitempty"`
	AudienceSummary     *string        `json:"audience_summary,omitempty"`
	ValueProposition    *string        `json:"value_proposition,omitempty"`
	CTAStyle            *string        `json:"cta_style,omitempty"`
	PrivacyPolicyURL    *string        `json:"privacy_policy_url,omitempty"`
	TermsURL            *string        `json:"terms_url,omitempty"`
	ContactEmail        *string        `json:"contact_email,omitempty"`
	ContactPhone        *string        `json:"contact_phone,omitempty"`
	LinkedInURL         *string        `json:"linkedin_url,omitempty"`
	FacebookURL         *string        `json:"facebook_url,omitempty"`
	InstagramURL        *string        `json:"instagram_url,omitempty"`
	XURL                *string        `json:"x_url,omitempty"`
	YouTubeURL          *string        `json:"youtube_url,omitempty"`
	WhatsAppNumber      *string        `json:"whatsapp_number,omitempty"`
	DefaultUTMSource    *string        `json:"default_utm_source,omitempty"`
	DefaultUTMMedium    *string        `json:"default_utm_medium,omitempty"`
	DefaultUTMCampaign  *string        `json:"default_utm_campaign,omitempty"`
	ComplianceFooter    *string        `json:"compliance_footer,omitempty"`
	DisallowedClaims    []string       `json:"disallowed_claims"`
	RequiredDisclosures []string       `json:"required_disclosures"`
	Metadata            map[string]any `json:"metadata"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}
