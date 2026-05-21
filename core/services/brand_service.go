package services

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type BrandService struct {
	brands ports.BrandRepository
	leads  ports.LeadRepository
}

func NewBrandService(brands ports.BrandRepository, leads ports.LeadRepository) *BrandService {
	return &BrandService{brands: brands, leads: leads}
}

func (s *BrandService) GetBrandProfile(ctx context.Context, tenantID uuid.UUID) (*domain.BrandProfile, error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	brand, err := s.brands.GetBrandProfile(ctx, tenantID)
	if err == nil {
		return brand, nil
	}
	return defaultBrandProfile(tenantID), nil
}

func (s *BrandService) UpsertBrandProfile(ctx context.Context, tenantID uuid.UUID, input ports.BrandProfileInput) (*domain.BrandProfile, error) {
	name := strings.TrimSpace(input.BrandName)
	if tenantID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}
	now := time.Now().UTC()
	brand := &domain.BrandProfile{
		ID:                  uuid.New(),
		TenantID:            tenantID,
		BrandName:           name,
		LegalName:           trimPtr(input.LegalName),
		Tagline:             trimPtr(input.Tagline),
		Description:         trimPtr(input.Description),
		WebsiteURL:          trimPtr(input.WebsiteURL),
		LogoURL:             trimPtr(input.LogoURL),
		FaviconURL:          trimPtr(input.FaviconURL),
		PrimaryColor:        colorOrDefault(input.PrimaryColor, "#162531"),
		SecondaryColor:      colorOrDefault(input.SecondaryColor, "#588368"),
		AccentColor:         colorOrDefault(input.AccentColor, "#f25a29"),
		BackgroundColor:     colorOrDefault(input.BackgroundColor, "#f9f9ff"),
		TextColor:           colorOrDefault(input.TextColor, "#111c2d"),
		FontFamily:          trimPtr(input.FontFamily),
		ToneOfVoice:         trimPtr(input.ToneOfVoice),
		AudienceSummary:     trimPtr(input.AudienceSummary),
		ValueProposition:    trimPtr(input.ValueProposition),
		CTAStyle:            trimPtr(input.CTAStyle),
		PrivacyPolicyURL:    trimPtr(input.PrivacyPolicyURL),
		TermsURL:            trimPtr(input.TermsURL),
		ContactEmail:        lowerPtr(input.ContactEmail),
		ContactPhone:        trimPtr(input.ContactPhone),
		LinkedInURL:         trimPtr(input.LinkedInURL),
		FacebookURL:         trimPtr(input.FacebookURL),
		InstagramURL:        trimPtr(input.InstagramURL),
		XURL:                trimPtr(input.XURL),
		YouTubeURL:          trimPtr(input.YouTubeURL),
		WhatsAppNumber:      trimPtr(input.WhatsAppNumber),
		DefaultUTMSource:    trimPtr(input.DefaultUTMSource),
		DefaultUTMMedium:    trimPtr(input.DefaultUTMMedium),
		DefaultUTMCampaign:  trimPtr(input.DefaultUTMCampaign),
		ComplianceFooter:    trimPtr(input.ComplianceFooter),
		DisallowedClaims:    compactStrings(input.DisallowedClaims),
		RequiredDisclosures: compactStrings(input.RequiredDisclosures),
		Metadata:            mapOrEmpty(input.Metadata),
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	return s.brands.UpsertBrandProfile(ctx, brand)
}

func (s *BrandService) GetPublicLeadCaptureConfig(ctx context.Context, formKey string) (*ports.PublicLeadCaptureConfig, error) {
	form, err := s.leads.GetLeadCaptureFormByKey(ctx, strings.TrimSpace(formKey))
	if err != nil {
		return nil, err
	}
	brand, err := s.GetBrandProfile(ctx, form.TenantID)
	if err != nil {
		return nil, err
	}
	return &ports.PublicLeadCaptureConfig{Form: form, Brand: brand, CaptchaRequired: form.CaptchaEnabled}, nil
}

func defaultBrandProfile(tenantID uuid.UUID) *domain.BrandProfile {
	now := time.Now().UTC()
	return &domain.BrandProfile{
		ID:                  uuid.Nil,
		TenantID:            tenantID,
		BrandName:           "Citual",
		PrimaryColor:        "#162531",
		SecondaryColor:      "#588368",
		AccentColor:         "#f25a29",
		BackgroundColor:     "#f9f9ff",
		TextColor:           "#111c2d",
		DisallowedClaims:    []string{},
		RequiredDisclosures: []string{},
		Metadata:            map[string]any{},
		CreatedAt:           now,
		UpdatedAt:           now,
	}
}

func colorOrDefault(value, fallback string) string {
	value = strings.TrimSpace(value)
	if hexColorPattern.MatchString(value) {
		return value
	}
	return fallback
}

func compactStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
