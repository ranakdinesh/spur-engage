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

func (s *Store) CreateContact(ctx context.Context, contact *domain.Contact) (*domain.Contact, error) {
	row, err := s.queries.CreateContact(ctx, sqlc.CreateContactParams{
		ID:             contact.ID,
		TenantID:       contact.TenantID,
		CompanyID:      uuidToPg(contact.CompanyID),
		FirstName:      contact.FirstName,
		LastName:       contact.LastName,
		DisplayName:    contact.DisplayName,
		Email:          contact.Email,
		Phone:          contact.Phone,
		Title:          contact.Title,
		LifecycleStage: string(contact.LifecycleStage),
		Source:         contact.Source,
		OwnerUserID:    uuidToPg(contact.OwnerUserID),
		Language:       contact.Language,
		Timezone:       contact.Timezone,
		Tags:           contact.Tags,
		CustomFields:   rawJSON(contact.CustomFields),
		Status:         string(contact.Status),
	})
	if err != nil {
		return nil, err
	}
	return mapContact(row), nil
}

func (s *Store) GetContact(ctx context.Context, tenantID, contactID uuid.UUID) (*domain.Contact, error) {
	row, err := s.queries.GetContact(ctx, sqlc.GetContactParams{TenantID: tenantID, ID: contactID})
	if err != nil {
		return nil, err
	}
	return mapContact(row), nil
}

func (s *Store) FindContactByIdentity(ctx context.Context, tenantID uuid.UUID, email, phone *string) (*domain.Contact, error) {
	row, err := s.queries.FindContactByIdentity(ctx, sqlc.FindContactByIdentityParams{
		TenantID: tenantID,
		Email:    email,
		Phone:    phone,
	})
	if err != nil {
		return nil, err
	}
	return mapContact(row), nil
}

func (s *Store) ListContacts(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Contact], error) {
	rows, err := s.queries.ListContacts(ctx, sqlc.ListContactsParams{
		TenantID:    tenantID,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.Contact]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		contact, total := mapContactListRow(row)
		result.Data = append(result.Data, contact)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateContact(ctx context.Context, contact *domain.Contact) (*domain.Contact, error) {
	row, err := s.queries.UpdateContact(ctx, sqlc.UpdateContactParams{
		TenantID:       contact.TenantID,
		ID:             contact.ID,
		CompanyID:      uuidToPg(contact.CompanyID),
		FirstName:      contact.FirstName,
		LastName:       contact.LastName,
		DisplayName:    contact.DisplayName,
		Email:          contact.Email,
		Phone:          contact.Phone,
		Title:          contact.Title,
		LifecycleStage: string(contact.LifecycleStage),
		Source:         contact.Source,
		OwnerUserID:    uuidToPg(contact.OwnerUserID),
		Language:       contact.Language,
		Timezone:       contact.Timezone,
		Tags:           contact.Tags,
		CustomFields:   rawJSON(contact.CustomFields),
	})
	if err != nil {
		return nil, err
	}
	return mapContact(row), nil
}

func (s *Store) ArchiveContact(ctx context.Context, tenantID, contactID uuid.UUID) error {
	rows, err := s.queries.ArchiveContact(ctx, sqlc.ArchiveContactParams{TenantID: tenantID, ID: contactID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
