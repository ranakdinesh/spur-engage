package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type ContactService struct {
	contacts  ports.ContactRepository
	companies ports.CompanyRepository
}

func NewContactService(contacts ports.ContactRepository, companies ports.CompanyRepository) *ContactService {
	return &ContactService{contacts: contacts, companies: companies}
}

func (s *ContactService) CreateContact(ctx context.Context, tenantID uuid.UUID, input ports.ContactCreateInput) (*domain.Contact, error) {
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(strings.TrimSpace(deref(input.FirstName)) + " " + strings.TrimSpace(deref(input.LastName)))
	}
	if tenantID == uuid.Nil || displayName == "" {
		return nil, ErrInvalidInput
	}
	companyID := input.CompanyID
	if companyID == nil && input.Email != nil {
		if linked, err := s.autoLinkCompany(ctx, tenantID, *input.Email); err == nil && linked != nil {
			companyID = &linked.ID
		}
	}
	stage := input.LifecycleStage
	if stage == "" {
		stage = domain.LifecycleStageLead
	}
	source := strings.TrimSpace(input.Source)
	if source == "" {
		source = "manual"
	}
	customFields := input.CustomFields
	if customFields == nil {
		customFields = map[string]any{}
	}
	contact := &domain.Contact{
		ID:             uuid.New(),
		TenantID:       tenantID,
		CompanyID:      companyID,
		FirstName:      trimPtr(input.FirstName),
		LastName:       trimPtr(input.LastName),
		DisplayName:    displayName,
		Email:          lowerPtr(input.Email),
		Phone:          trimPtr(input.Phone),
		Title:          trimPtr(input.Title),
		LifecycleStage: stage,
		Source:         source,
		OwnerUserID:    input.OwnerUserID,
		Language:       trimPtr(input.Language),
		Timezone:       trimPtr(input.Timezone),
		Tags:           input.Tags,
		CustomFields:   customFields,
		Status:         domain.RecordStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	return s.contacts.CreateContact(ctx, contact)
}

func (s *ContactService) GetContact(ctx context.Context, tenantID, contactID uuid.UUID) (*domain.Contact, error) {
	return s.contacts.GetContact(ctx, tenantID, contactID)
}

func (s *ContactService) FindContactByIdentity(ctx context.Context, tenantID uuid.UUID, email, phone *string) (*domain.Contact, error) {
	return s.contacts.FindContactByIdentity(ctx, tenantID, lowerPtr(email), trimPtr(phone))
}

func (s *ContactService) ListContacts(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Contact], error) {
	normalizeListOptions(&opt)
	return s.contacts.ListContacts(ctx, tenantID, opt)
}

func (s *ContactService) UpdateContact(ctx context.Context, tenantID, contactID uuid.UUID, input ports.ContactUpdateInput) (*domain.Contact, error) {
	contact, err := s.contacts.GetContact(ctx, tenantID, contactID)
	if err != nil {
		return nil, err
	}
	if input.CompanyID != nil {
		contact.CompanyID = input.CompanyID
	}
	if input.FirstName != nil {
		contact.FirstName = trimPtr(input.FirstName)
	}
	if input.LastName != nil {
		contact.LastName = trimPtr(input.LastName)
	}
	if input.DisplayName != nil {
		name := strings.TrimSpace(*input.DisplayName)
		if name == "" {
			return nil, ErrInvalidInput
		}
		contact.DisplayName = name
	}
	if input.Email != nil {
		contact.Email = lowerPtr(input.Email)
	}
	if input.Phone != nil {
		contact.Phone = trimPtr(input.Phone)
	}
	if input.Title != nil {
		contact.Title = trimPtr(input.Title)
	}
	if input.LifecycleStage != nil {
		contact.LifecycleStage = *input.LifecycleStage
	}
	if input.Source != nil {
		contact.Source = strings.TrimSpace(*input.Source)
	}
	if input.OwnerUserID != nil {
		contact.OwnerUserID = input.OwnerUserID
	}
	if input.Language != nil {
		contact.Language = trimPtr(input.Language)
	}
	if input.Timezone != nil {
		contact.Timezone = trimPtr(input.Timezone)
	}
	if input.Tags != nil {
		contact.Tags = input.Tags
	}
	if input.CustomFields != nil {
		contact.CustomFields = input.CustomFields
	}
	contact.UpdatedAt = time.Now().UTC()
	return s.contacts.UpdateContact(ctx, contact)
}

func (s *ContactService) ArchiveContact(ctx context.Context, tenantID, contactID uuid.UUID) error {
	return s.contacts.ArchiveContact(ctx, tenantID, contactID)
}

func (s *ContactService) autoLinkCompany(ctx context.Context, tenantID uuid.UUID, email string) (*domain.Company, error) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(email)), "@")
	if len(parts) != 2 || parts[1] == "" {
		return nil, nil
	}
	domainName := parts[1]
	if company, err := s.companies.GetCompanyByDomain(ctx, tenantID, domainName); err == nil {
		return company, nil
	}
	name := strings.TrimSuffix(domainName, "."+lastDomainSegment(domainName))
	if name == "" {
		name = domainName
	}
	name = strings.Title(strings.ReplaceAll(name, "-", " "))
	return s.companies.CreateCompany(ctx, &domain.Company{
		ID:         uuid.New(),
		TenantID:   tenantID,
		Name:       name,
		Domain:     &domainName,
		Health:     domain.CompanyHealthUnknown,
		Enrichment: map[string]any{"auto_created": true, "source": "contact_email_domain"},
		Tags:       []string{"auto-linked"},
		Metadata:   map[string]any{},
		Status:     domain.RecordStatusActive,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	})
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func lowerPtr(value *string) *string {
	trimmed := trimPtr(value)
	if trimmed == nil {
		return nil
	}
	lowered := strings.ToLower(*trimmed)
	return &lowered
}

func lastDomainSegment(value string) string {
	parts := strings.Split(value, ".")
	if len(parts) == 0 {
		return value
	}
	return parts[len(parts)-1]
}
