package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type inboxRepoStub struct {
	thread  *domain.InboxThread
	message *domain.InboxMessage
	updated *domain.InboxThread
}

func (s *inboxRepoStub) UpsertInboxMessage(context.Context, uuid.UUID, ports.InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	return s.thread, s.message, nil
}

func (s *inboxRepoStub) AddInboxMessage(context.Context, uuid.UUID, uuid.UUID, ports.InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	return nil, nil, nil
}

func (s *inboxRepoStub) GetInboxThread(context.Context, uuid.UUID, uuid.UUID) (*domain.InboxThread, error) {
	return s.thread, nil
}

func (s *inboxRepoStub) ListInboxThreads(context.Context, uuid.UUID, ports.InboxThreadListOptions) (*ports.ListResult[domain.InboxThread], error) {
	return nil, nil
}

func (s *inboxRepoStub) ListInboxMessages(context.Context, uuid.UUID, uuid.UUID, ports.ListOptions) (*ports.ListResult[domain.InboxMessage], error) {
	return nil, nil
}

func (s *inboxRepoStub) UpdateInboxThread(_ context.Context, thread *domain.InboxThread) (*domain.InboxThread, error) {
	s.updated = thread
	return thread, nil
}

func (s *inboxRepoStub) ArchiveInboxThread(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type contactServiceStub struct {
	created ports.ContactCreateInput
	contact *domain.Contact
}

func (s *contactServiceStub) CreateContact(_ context.Context, tenantID uuid.UUID, input ports.ContactCreateInput) (*domain.Contact, error) {
	s.created = input
	contact := &domain.Contact{
		ID:             uuid.New(),
		TenantID:       tenantID,
		DisplayName:    input.DisplayName,
		Email:          input.Email,
		Phone:          input.Phone,
		LifecycleStage: input.LifecycleStage,
		Source:         input.Source,
		Status:         domain.RecordStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	s.contact = contact
	return contact, nil
}

func (s *contactServiceStub) GetContact(context.Context, uuid.UUID, uuid.UUID) (*domain.Contact, error) {
	return nil, nil
}

func (s *contactServiceStub) FindContactByIdentity(context.Context, uuid.UUID, *string, *string) (*domain.Contact, error) {
	return nil, errors.New("not found")
}

func (s *contactServiceStub) ListContacts(context.Context, uuid.UUID, ports.ListOptions) (*ports.ListResult[domain.Contact], error) {
	return nil, nil
}

func (s *contactServiceStub) UpdateContact(context.Context, uuid.UUID, uuid.UUID, ports.ContactUpdateInput) (*domain.Contact, error) {
	return nil, nil
}

func (s *contactServiceStub) ArchiveContact(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type leadServiceStub struct {
	created ports.LeadCreateInput
	lead    *domain.Lead
}

func (s *leadServiceStub) CreateLead(_ context.Context, tenantID uuid.UUID, input ports.LeadCreateInput) (*domain.Lead, error) {
	s.created = input
	lead := &domain.Lead{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Source:       input.Source,
		Channel:      input.Channel,
		Status:       input.Status,
		Stage:        input.Stage,
		Name:         input.Name,
		Email:        input.Email,
		Phone:        input.Phone,
		InterestArea: input.InterestArea,
		Priority:     input.Priority,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	s.lead = lead
	return lead, nil
}

func (s *leadServiceStub) CreateLeadCaptureForm(context.Context, uuid.UUID, ports.LeadCaptureFormCreateInput) (*domain.LeadCaptureForm, error) {
	return nil, nil
}

func (s *leadServiceStub) GetLeadCaptureForm(context.Context, uuid.UUID, uuid.UUID) (*domain.LeadCaptureForm, error) {
	return nil, nil
}

func (s *leadServiceStub) ListLeadCaptureForms(context.Context, uuid.UUID, ports.ListOptions) (*ports.ListResult[domain.LeadCaptureForm], error) {
	return nil, nil
}

func (s *leadServiceStub) UpdateLeadCaptureForm(context.Context, uuid.UUID, uuid.UUID, ports.LeadCaptureFormUpdateInput) (*domain.LeadCaptureForm, error) {
	return nil, nil
}

func (s *leadServiceStub) ArchiveLeadCaptureForm(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (s *leadServiceStub) CapturePublicLead(context.Context, string, ports.PublicLeadCaptureInput, string, string, string) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) GetLead(context.Context, uuid.UUID, uuid.UUID) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) ListLeads(context.Context, uuid.UUID, ports.LeadListOptions) (*ports.ListResult[domain.Lead], error) {
	return nil, nil
}

func (s *leadServiceStub) UpdateLead(context.Context, uuid.UUID, uuid.UUID, ports.LeadUpdateInput) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) AssignLead(context.Context, uuid.UUID, uuid.UUID, *uuid.UUID) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) ArchiveLead(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (s *leadServiceStub) QualifyLead(context.Context, uuid.UUID, uuid.UUID) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) RejectLead(context.Context, uuid.UUID, uuid.UUID, string) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) MarkLeadSpam(context.Context, uuid.UUID, uuid.UUID, string) (*domain.Lead, error) {
	return nil, nil
}

func (s *leadServiceStub) ConvertLead(context.Context, uuid.UUID, uuid.UUID, ports.LeadConvertInput) (*domain.Lead, error) {
	return nil, nil
}

func TestInboxServiceAutoCapturesInboundEmailContact(t *testing.T) {
	tenantID := uuid.New()
	thread := &domain.InboxThread{
		ID:                 uuid.New(),
		TenantID:           tenantID,
		Channel:            domain.InboxChannelEmail,
		ParticipantAddress: "buyer@example.com",
		Status:             domain.InboxThreadStatusOpen,
		Priority:           domain.TaskPriorityMedium,
		Metadata:           map[string]any{},
	}
	repo := &inboxRepoStub{
		thread: thread,
		message: &domain.InboxMessage{
			ID:        uuid.New(),
			TenantID:  tenantID,
			ThreadID:  thread.ID,
			Direction: domain.InboxDirectionInbound,
			Channel:   domain.InboxChannelEmail,
		},
	}
	contacts := &contactServiceStub{}
	leads := &leadServiceStub{}
	service := NewInboxService(repo, contacts, leads)

	updated, _, err := service.IngestMessageEvent(context.Background(), tenantID, ports.InboxMessageEventInput{
		Channel:            domain.InboxChannelEmail,
		Direction:          domain.InboxDirectionInbound,
		ParticipantAddress: "buyer@example.com",
		ParticipantName:    stringPtr("Buyer One"),
		MessageType:        "text",
		TextBody:           stringPtr("I want to know more."),
	})
	if err != nil {
		t.Fatalf("IngestMessageEvent() error = %v", err)
	}
	if repo.updated == nil || updated.ContactID == nil || *updated.ContactID != contacts.contact.ID {
		t.Fatalf("expected inbox thread to be linked to auto-captured contact")
	}
	if contacts.created.Source != "inbox_auto_capture" || contacts.created.Email == nil || *contacts.created.Email != "buyer@example.com" {
		t.Fatalf("unexpected captured contact input: %+v", contacts.created)
	}
	if leads.created.Source != domain.LeadSourceEmail || leads.created.Email == nil || *leads.created.Email != "buyer@example.com" {
		t.Fatalf("unexpected captured lead input: %+v", leads.created)
	}
}
