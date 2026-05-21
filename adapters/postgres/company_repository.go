package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateCompany(ctx context.Context, company *domain.Company) (*domain.Company, error) {
	row, err := s.queries.CreateCompany(ctx, sqlc.CreateCompanyParams{
		ID:          company.ID,
		TenantID:    company.TenantID,
		Name:        company.Name,
		Domain:      company.Domain,
		Website:     company.Website,
		Industry:    company.Industry,
		Size:        companySizeToString(company.Size),
		Health:      string(company.Health),
		Phone:       company.Phone,
		Description: company.Description,
		OwnerUserID: uuidToPg(company.OwnerUserID),
		Enrichment:  rawJSON(company.Enrichment),
		Tags:        company.Tags,
		Metadata:    rawJSON(company.Metadata),
		Status:      string(company.Status),
	})
	if err != nil {
		return nil, err
	}
	return mapCompany(row), nil
}

func (s *Store) GetCompany(ctx context.Context, tenantID, companyID uuid.UUID) (*domain.Company, error) {
	row, err := s.queries.GetCompany(ctx, sqlc.GetCompanyParams{TenantID: tenantID, ID: companyID})
	if err != nil {
		return nil, err
	}
	return mapCompany(row), nil
}

func (s *Store) GetCompanyByDomain(ctx context.Context, tenantID uuid.UUID, domainName string) (*domain.Company, error) {
	row, err := s.queries.GetCompanyByDomain(ctx, sqlc.GetCompanyByDomainParams{TenantID: tenantID, Lower: domainName})
	if err != nil {
		return nil, err
	}
	return mapCompany(row), nil
}

func (s *Store) ListCompanies(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Company], error) {
	rows, err := s.queries.ListCompanies(ctx, sqlc.ListCompaniesParams{
		TenantID:    tenantID,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.Company]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		company, total := mapCompanyListRow(row)
		result.Data = append(result.Data, company)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateCompany(ctx context.Context, company *domain.Company) (*domain.Company, error) {
	row, err := s.queries.UpdateCompany(ctx, sqlc.UpdateCompanyParams{
		TenantID:    company.TenantID,
		ID:          company.ID,
		Name:        company.Name,
		Domain:      company.Domain,
		Website:     company.Website,
		Industry:    company.Industry,
		Size:        companySizeToString(company.Size),
		Health:      string(company.Health),
		Phone:       company.Phone,
		Description: company.Description,
		OwnerUserID: uuidToPg(company.OwnerUserID),
		Enrichment:  rawJSON(company.Enrichment),
		Tags:        company.Tags,
		Metadata:    rawJSON(company.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapCompany(row), nil
}

func (s *Store) ArchiveCompany(ctx context.Context, tenantID, companyID uuid.UUID) error {
	rows, err := s.queries.ArchiveCompany(ctx, sqlc.ArchiveCompanyParams{TenantID: tenantID, ID: companyID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
