package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

func (s *Store) UpsertBrandProfile(ctx context.Context, brand *domain.BrandProfile) (*domain.BrandProfile, error) {
	row, err := s.queries.UpsertBrandProfile(ctx, sqlc.UpsertBrandProfileParams{
		ID:                  brand.ID,
		TenantID:            brand.TenantID,
		BrandName:           brand.BrandName,
		LegalName:           brand.LegalName,
		Tagline:             brand.Tagline,
		Description:         brand.Description,
		WebsiteUrl:          brand.WebsiteURL,
		LogoUrl:             brand.LogoURL,
		FaviconUrl:          brand.FaviconURL,
		PrimaryColor:        brand.PrimaryColor,
		SecondaryColor:      brand.SecondaryColor,
		AccentColor:         brand.AccentColor,
		BackgroundColor:     brand.BackgroundColor,
		TextColor:           brand.TextColor,
		FontFamily:          brand.FontFamily,
		ToneOfVoice:         brand.ToneOfVoice,
		AudienceSummary:     brand.AudienceSummary,
		ValueProposition:    brand.ValueProposition,
		CtaStyle:            brand.CTAStyle,
		PrivacyPolicyUrl:    brand.PrivacyPolicyURL,
		TermsUrl:            brand.TermsURL,
		ContactEmail:        brand.ContactEmail,
		ContactPhone:        brand.ContactPhone,
		LinkedinUrl:         brand.LinkedInURL,
		FacebookUrl:         brand.FacebookURL,
		InstagramUrl:        brand.InstagramURL,
		XUrl:                brand.XURL,
		YoutubeUrl:          brand.YouTubeURL,
		WhatsappNumber:      brand.WhatsAppNumber,
		DefaultUtmSource:    brand.DefaultUTMSource,
		DefaultUtmMedium:    brand.DefaultUTMMedium,
		DefaultUtmCampaign:  brand.DefaultUTMCampaign,
		ComplianceFooter:    brand.ComplianceFooter,
		DisallowedClaims:    brand.DisallowedClaims,
		RequiredDisclosures: brand.RequiredDisclosures,
		Metadata:            rawJSON(brand.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapBrandProfile(row), nil
}

func (s *Store) GetBrandProfile(ctx context.Context, tenantID uuid.UUID) (*domain.BrandProfile, error) {
	row, err := s.queries.GetBrandProfile(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return mapBrandProfile(row), nil
}
