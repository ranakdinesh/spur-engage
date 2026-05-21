package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error) {
	row, err := s.queries.CreateLead(ctx, sqlc.CreateLeadParams{
		ID:               lead.ID,
		TenantID:         lead.TenantID,
		Source:           string(lead.Source),
		SourceDetail:     lead.SourceDetail,
		Channel:          string(lead.Channel),
		Status:           string(lead.Status),
		Stage:            lead.Stage,
		Name:             lead.Name,
		Email:            lead.Email,
		Phone:            lead.Phone,
		CompanyName:      lead.CompanyName,
		Website:          lead.Website,
		Country:          lead.Country,
		City:             lead.City,
		InterestArea:     string(lead.InterestArea),
		Message:          lead.Message,
		BudgetRange:      lead.BudgetRange,
		Timeline:         lead.Timeline,
		UtmSource:        lead.UTMSource,
		UtmMedium:        lead.UTMMedium,
		UtmCampaign:      lead.UTMCampaign,
		UtmTerm:          lead.UTMTerm,
		UtmContent:       lead.UTMContent,
		ReferrerUrl:      lead.ReferrerURL,
		LandingPageUrl:   lead.LandingPageURL,
		IpAddress:        lead.IPAddress,
		UserAgent:        lead.UserAgent,
		ConsentStatus:    lead.ConsentStatus,
		Score:            int32(lead.Score),
		Priority:         string(lead.Priority),
		AssignedToUserID: uuidToPg(lead.AssignedToUserID),
		ExternalID:       lead.ExternalID,
		Evidence:         rawJSON(lead.Evidence),
		AiInsights:       rawJSON(lead.AIInsights),
		Metadata:         rawJSON(lead.Metadata),
		RejectedReason:   lead.RejectedReason,
		LostReason:       lead.LostReason,
	})
	if err != nil {
		return nil, err
	}
	return mapLead(row), nil
}

func (s *Store) GetLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error) {
	row, err := s.queries.GetLead(ctx, sqlc.GetLeadParams{TenantID: tenantID, ID: leadID})
	if err != nil {
		return nil, err
	}
	return mapLead(row), nil
}

func (s *Store) ListLeads(ctx context.Context, tenantID uuid.UUID, opt ports.LeadListOptions) (*ports.ListResult[domain.Lead], error) {
	rows, err := s.queries.ListLeads(ctx, sqlc.ListLeadsParams{
		TenantID:    tenantID,
		Status:      opt.Status,
		Source:      opt.Source,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.Lead]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		lead, total := mapLeadListRow(row)
		result.Data = append(result.Data, lead)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error) {
	row, err := s.queries.UpdateLead(ctx, sqlc.UpdateLeadParams{
		TenantID:           lead.TenantID,
		ID:                 lead.ID,
		SourceDetail:       lead.SourceDetail,
		Channel:            string(lead.Channel),
		Status:             string(lead.Status),
		Stage:              lead.Stage,
		Name:               lead.Name,
		Email:              lead.Email,
		Phone:              lead.Phone,
		CompanyName:        lead.CompanyName,
		Website:            lead.Website,
		Country:            lead.Country,
		City:               lead.City,
		InterestArea:       string(lead.InterestArea),
		Message:            lead.Message,
		BudgetRange:        lead.BudgetRange,
		Timeline:           lead.Timeline,
		ConsentStatus:      lead.ConsentStatus,
		Score:              int32(lead.Score),
		Priority:           string(lead.Priority),
		AssignedToUserID:   uuidToPg(lead.AssignedToUserID),
		ConvertedContactID: uuidToPg(lead.ConvertedContactID),
		ConvertedCompanyID: uuidToPg(lead.ConvertedCompanyID),
		ConvertedDealID:    uuidToPg(lead.ConvertedDealID),
		Evidence:           rawJSON(lead.Evidence),
		AiInsights:         rawJSON(lead.AIInsights),
		Metadata:           rawJSON(lead.Metadata),
		RejectedReason:     lead.RejectedReason,
		LostReason:         lead.LostReason,
	})
	if err != nil {
		return nil, err
	}
	return mapLead(row), nil
}

func (s *Store) ArchiveLead(ctx context.Context, tenantID, leadID uuid.UUID) error {
	rows, err := s.queries.ArchiveLead(ctx, sqlc.ArchiveLeadParams{TenantID: tenantID, ID: leadID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) CountLeadsByCaptureFormSince(ctx context.Context, tenantID uuid.UUID, formKey string, since time.Time) (int, error) {
	count, err := s.queries.CountLeadsByCaptureFormSince(ctx, sqlc.CountLeadsByCaptureFormSinceParams{
		TenantID: tenantID,
		FormKey:  formKey,
		Since:    since,
	})
	return int(count), err
}

func (s *Store) CreateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error) {
	row, err := s.queries.CreateLeadCaptureForm(ctx, sqlc.CreateLeadCaptureFormParams{
		ID:               form.ID,
		TenantID:         form.TenantID,
		Name:             form.Name,
		FormKey:          form.FormKey,
		DefaultSource:    string(form.DefaultSource),
		DefaultChannel:   string(form.DefaultChannel),
		AllowedOrigins:   form.AllowedOrigins,
		RequireConsent:   form.RequireConsent,
		CaptchaEnabled:   form.CaptchaEnabled,
		DailyLimit:       int32(form.DailyLimit),
		NotifyUserID:     uuidToPg(form.NotifyUserID),
		AutoAssignUserID: uuidToPg(form.AutoAssignUserID),
		Metadata:         rawJSON(form.Metadata),
		Status:           string(form.Status),
	})
	if err != nil {
		return nil, err
	}
	return mapLeadCaptureForm(row), nil
}

func (s *Store) GetLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) (*domain.LeadCaptureForm, error) {
	row, err := s.queries.GetLeadCaptureForm(ctx, sqlc.GetLeadCaptureFormParams{TenantID: tenantID, ID: formID})
	if err != nil {
		return nil, err
	}
	return mapLeadCaptureForm(row), nil
}

func (s *Store) GetLeadCaptureFormByKey(ctx context.Context, formKey string) (*domain.LeadCaptureForm, error) {
	row, err := s.queries.GetLeadCaptureFormByKey(ctx, formKey)
	if err != nil {
		return nil, err
	}
	return mapLeadCaptureForm(row), nil
}

func (s *Store) ListLeadCaptureForms(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.LeadCaptureForm], error) {
	rows, err := s.queries.ListLeadCaptureForms(ctx, sqlc.ListLeadCaptureFormsParams{
		TenantID:    tenantID,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.LeadCaptureForm]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		form, total := mapLeadCaptureFormListRow(row)
		result.Data = append(result.Data, form)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error) {
	row, err := s.queries.UpdateLeadCaptureForm(ctx, sqlc.UpdateLeadCaptureFormParams{
		TenantID:         form.TenantID,
		ID:               form.ID,
		Name:             form.Name,
		DefaultSource:    string(form.DefaultSource),
		DefaultChannel:   string(form.DefaultChannel),
		AllowedOrigins:   form.AllowedOrigins,
		RequireConsent:   form.RequireConsent,
		CaptchaEnabled:   form.CaptchaEnabled,
		DailyLimit:       int32(form.DailyLimit),
		NotifyUserID:     uuidToPg(form.NotifyUserID),
		AutoAssignUserID: uuidToPg(form.AutoAssignUserID),
		Metadata:         rawJSON(form.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapLeadCaptureForm(row), nil
}

func (s *Store) ArchiveLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) error {
	rows, err := s.queries.ArchiveLeadCaptureForm(ctx, sqlc.ArchiveLeadCaptureFormParams{TenantID: tenantID, ID: formID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
