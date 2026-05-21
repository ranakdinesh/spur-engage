package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

var ErrInvalidInput = errors.New("engage: invalid input")
var ErrPublicLeadAbuse = errors.New("engage: public lead abuse detected")
var ErrPublicLeadDrop = errors.New("engage: public lead connection should be dropped")

type CompanyService struct {
	repo ports.CompanyRepository
}

func NewCompanyService(repo ports.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) CreateCompany(ctx context.Context, tenantID uuid.UUID, input ports.CompanyCreateInput) (*domain.Company, error) {
	name := strings.TrimSpace(input.Name)
	if tenantID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}
	company := &domain.Company{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Name:        name,
		Domain:      normalizeDomainPtr(input.Domain),
		Website:     trimPtr(input.Website),
		Industry:    trimPtr(input.Industry),
		Size:        input.Size,
		Health:      domain.CompanyHealthUnknown,
		Phone:       trimPtr(input.Phone),
		Description: trimPtr(input.Description),
		OwnerUserID: input.OwnerUserID,
		Enrichment:  map[string]any{},
		Tags:        input.Tags,
		Metadata:    map[string]any{},
		Status:      domain.RecordStatusActive,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	return s.repo.CreateCompany(ctx, company)
}

func (s *CompanyService) GetCompany(ctx context.Context, tenantID, companyID uuid.UUID) (*domain.Company, error) {
	return s.repo.GetCompany(ctx, tenantID, companyID)
}

func (s *CompanyService) ListCompanies(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Company], error) {
	normalizeListOptions(&opt)
	return s.repo.ListCompanies(ctx, tenantID, opt)
}

func (s *CompanyService) UpdateCompany(ctx context.Context, tenantID, companyID uuid.UUID, input ports.CompanyUpdateInput) (*domain.Company, error) {
	company, err := s.repo.GetCompany(ctx, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		company.Name = name
	}
	if input.Domain != nil {
		company.Domain = normalizeDomainPtr(input.Domain)
	}
	if input.Website != nil {
		company.Website = trimPtr(input.Website)
	}
	if input.Industry != nil {
		company.Industry = trimPtr(input.Industry)
	}
	if input.Size != nil {
		company.Size = input.Size
	}
	if input.Health != nil {
		company.Health = *input.Health
	}
	if input.Phone != nil {
		company.Phone = trimPtr(input.Phone)
	}
	if input.Description != nil {
		company.Description = trimPtr(input.Description)
	}
	if input.OwnerUserID != nil {
		company.OwnerUserID = input.OwnerUserID
	}
	if input.Tags != nil {
		company.Tags = input.Tags
	}
	company.UpdatedAt = time.Now().UTC()
	return s.repo.UpdateCompany(ctx, company)
}

func (s *CompanyService) ArchiveCompany(ctx context.Context, tenantID, companyID uuid.UUID) error {
	return s.repo.ArchiveCompany(ctx, tenantID, companyID)
}

func normalizeListOptions(opt *ports.ListOptions) {
	if opt.Limit <= 0 || opt.Limit > 100 {
		opt.Limit = 25
	}
	if opt.Offset < 0 {
		opt.Offset = 0
	}
	opt.Search = strings.TrimSpace(opt.Search)
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeDomainPtr(value *string) *string {
	trimmed := trimPtr(value)
	if trimmed == nil {
		return nil
	}
	domainName := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(*trimmed, "https://"), "http://"))
	domainName = strings.TrimPrefix(domainName, "www.")
	domainName = strings.Trim(domainName, "/")
	if idx := strings.Index(domainName, "/"); idx >= 0 {
		domainName = domainName[:idx]
	}
	if domainName == "" {
		return nil
	}
	return &domainName
}
