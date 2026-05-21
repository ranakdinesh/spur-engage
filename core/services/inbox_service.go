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

type InboxService struct {
	inbox      ports.InboxRepository
	contacts   ports.ContactService
	leads      ports.LeadService
	dispatcher ports.MessageDispatcher
}

func NewInboxService(inbox ports.InboxRepository, contacts ports.ContactService, leads ports.LeadService, dispatcher ...ports.MessageDispatcher) *InboxService {
	s := &InboxService{inbox: inbox, contacts: contacts, leads: leads}
	if len(dispatcher) > 0 {
		s.dispatcher = dispatcher[0]
	}
	return s
}

func (s *InboxService) IngestMessageEvent(ctx context.Context, tenantID uuid.UUID, input ports.InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	if tenantID == uuid.Nil {
		return nil, nil, ErrInvalidInput
	}
	if input.Channel == "" {
		input.Channel = domain.InboxChannelOther
	}
	if input.Direction == "" {
		input.Direction = domain.InboxDirectionInbound
	}
	input.ParticipantAddress = strings.TrimSpace(input.ParticipantAddress)
	if input.ParticipantAddress == "" {
		input.ParticipantAddress = strings.TrimSpace(deref(input.Sender))
	}
	if input.ParticipantAddress == "" {
		input.ParticipantAddress = strings.TrimSpace(deref(input.Recipient))
	}
	if input.ParticipantAddress == "" {
		return nil, nil, ErrInvalidInput
	}
	if strings.TrimSpace(input.MessageType) == "" {
		input.MessageType = "text"
	}
	input.Subject = trimPtr(input.Subject)
	input.TextBody = trimPtr(input.TextBody)
	input.MediaURL = trimPtr(input.MediaURL)
	input.Provider = trimPtr(input.Provider)
	input.ProviderStatus = trimPtr(input.ProviderStatus)
	input.Sender = trimPtr(input.Sender)
	input.Recipient = trimPtr(input.Recipient)
	input.ParticipantName = trimPtr(input.ParticipantName)
	if input.Metadata == nil {
		input.Metadata = map[string]any{}
	}
	thread, message, err := s.inbox.UpsertInboxMessage(ctx, tenantID, input)
	if err != nil {
		return nil, nil, err
	}
	if input.Direction == domain.InboxDirectionInbound && thread.ContactID == nil {
		if lead, err := s.captureInboundLead(ctx, tenantID, input); err == nil && lead != nil {
			if thread.Metadata == nil {
				thread.Metadata = map[string]any{}
			}
			thread.Metadata["auto_captured_lead"] = true
			thread.Metadata["auto_captured_lead_id"] = lead.ID.String()
		}
		if contact, err := s.captureInboundContact(ctx, tenantID, input); err == nil && contact != nil {
			thread.ContactID = &contact.ID
			thread.CompanyID = contact.CompanyID
			if thread.Metadata == nil {
				thread.Metadata = map[string]any{}
			}
			thread.Metadata["auto_captured_contact"] = true
			thread.Metadata["auto_capture_source"] = "inbox_inbound"
			if updated, updateErr := s.inbox.UpdateInboxThread(ctx, thread); updateErr == nil {
				thread = updated
			}
		}
	}
	return thread, message, nil
}

func (s *InboxService) GetInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error) {
	return s.inbox.GetInboxThread(ctx, tenantID, threadID)
}

func (s *InboxService) ListInboxThreads(ctx context.Context, tenantID uuid.UUID, opt ports.InboxThreadListOptions) (*ports.ListResult[domain.InboxThread], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(opt.Status)
	opt.Channel = strings.TrimSpace(opt.Channel)
	return s.inbox.ListInboxThreads(ctx, tenantID, opt)
}

func (s *InboxService) ListInboxMessages(ctx context.Context, tenantID, threadID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.InboxMessage], error) {
	normalizeListOptions(&opt)
	return s.inbox.ListInboxMessages(ctx, tenantID, threadID, opt)
}

func (s *InboxService) SendInboxReply(ctx context.Context, tenantID, threadID uuid.UUID, input ports.InboxReplyInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	if tenantID == uuid.Nil || threadID == uuid.Nil || strings.TrimSpace(input.TextBody) == "" {
		return nil, nil, ErrInvalidInput
	}
	if s.dispatcher == nil {
		return nil, nil, errors.New("engage message dispatcher is not configured")
	}
	thread, err := s.inbox.GetInboxThread(ctx, tenantID, threadID)
	if err != nil {
		return nil, nil, err
	}
	receipt, err := s.dispatcher.SendInboxReply(ctx, tenantID, ports.DispatchInboxReplyInput{
		ThreadID:       threadID,
		Channel:        thread.Channel,
		Recipient:      thread.ParticipantAddress,
		TextBody:       strings.TrimSpace(input.TextBody),
		Subject:        deref(thread.Subject),
		IdempotencyKey: strings.TrimSpace(input.IdempotencyKey),
		CorrelationID:  "engage.inbox_reply",
		Metadata:       input.Metadata,
	})
	if err != nil {
		return nil, nil, err
	}
	provider := "spur-template"
	status := receipt.Status
	externalMessageID := receipt.ProviderMessageID
	if externalMessageID == "" && receipt.MessageID != uuid.Nil {
		externalMessageID = receipt.MessageID.String()
	}
	occurredAt := receipt.CreatedAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	return s.inbox.AddInboxMessage(ctx, tenantID, threadID, ports.InboxMessageEventInput{
		Channel:                thread.Channel,
		ExternalConversationID: thread.ExternalConversationID,
		ExternalMessageID:      stringPtr(externalMessageID),
		Direction:              domain.InboxDirectionOutbound,
		Sender:                 nil,
		Recipient:              stringPtr(thread.ParticipantAddress),
		ParticipantAddress:     thread.ParticipantAddress,
		Subject:                thread.Subject,
		MessageType:            "text",
		TextBody:               stringPtr(strings.TrimSpace(input.TextBody)),
		Provider:               &provider,
		ProviderStatus:         &status,
		OccurredAt:             &occurredAt,
		ContactID:              thread.ContactID,
		CompanyID:              thread.CompanyID,
		DealID:                 thread.DealID,
		Metadata: map[string]any{
			"source":          "engage",
			"dispatch_status": receipt.Status,
			"message_id":      receipt.MessageID.String(),
			"accepted":        receipt.Accepted,
		},
	})
}

func (s *InboxService) UpdateInboxThread(ctx context.Context, tenantID, threadID uuid.UUID, input ports.InboxThreadUpdateInput) (*domain.InboxThread, error) {
	thread, err := s.inbox.GetInboxThread(ctx, tenantID, threadID)
	if err != nil {
		return nil, err
	}
	if input.Status != nil {
		thread.Status = *input.Status
	}
	if input.Priority != nil {
		thread.Priority = *input.Priority
	}
	if input.AssignedToUserID != nil {
		thread.AssignedToUserID = input.AssignedToUserID
	}
	if input.ContactID != nil {
		thread.ContactID = input.ContactID
	}
	if input.CompanyID != nil {
		thread.CompanyID = input.CompanyID
	}
	if input.DealID != nil {
		thread.DealID = input.DealID
	}
	return s.inbox.UpdateInboxThread(ctx, thread)
}

func (s *InboxService) MarkInboxThreadRead(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error) {
	thread, err := s.inbox.GetInboxThread(ctx, tenantID, threadID)
	if err != nil {
		return nil, err
	}
	thread.UnreadCount = 0
	return s.inbox.UpdateInboxThread(ctx, thread)
}

func (s *InboxService) ArchiveInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) error {
	return s.inbox.ArchiveInboxThread(ctx, tenantID, threadID)
}

func (s *InboxService) captureInboundLead(ctx context.Context, tenantID uuid.UUID, input ports.InboxMessageEventInput) (*domain.Lead, error) {
	if s.leads == nil {
		return nil, nil
	}
	email, phone := identityFromInbox(input)
	name := strings.TrimSpace(deref(input.ParticipantName))
	if name == "" {
		name = strings.TrimSpace(input.ParticipantAddress)
	}
	if name == "" {
		name = "Inbound lead"
	}
	source := domain.LeadSourceOther
	switch input.Channel {
	case domain.InboxChannelEmail:
		source = domain.LeadSourceEmail
	case domain.InboxChannelSMS:
		source = domain.LeadSourceSMS
	case domain.InboxChannelWhatsApp:
		source = domain.LeadSourceWhatsApp
	case domain.InboxChannelWeb:
		source = domain.LeadSourceWebsite
	}
	status := domain.LeadStatusCaptured
	return s.leads.CreateLead(ctx, tenantID, ports.LeadCreateInput{
		Source:        source,
		Channel:       input.Channel,
		Status:        status,
		Stage:         "captured",
		Name:          name,
		Email:         email,
		Phone:         phone,
		InterestArea:  domain.LeadInterestUnknown,
		Message:       input.TextBody,
		ConsentStatus: "unknown",
		Priority:      domain.LeadPriorityMedium,
		ExternalID:    input.ExternalMessageID,
		Metadata: map[string]any{
			"source":                   "inbox_auto_capture",
			"inbox_channel":            input.Channel,
			"external_conversation_id": input.ExternalConversationID,
			"provider":                 input.Provider,
		},
	})
}

func (s *InboxService) captureInboundContact(ctx context.Context, tenantID uuid.UUID, input ports.InboxMessageEventInput) (*domain.Contact, error) {
	if s.contacts == nil {
		return nil, nil
	}
	email, phone := identityFromInbox(input)
	if email == nil && phone == nil {
		return nil, nil
	}
	if existing, err := s.contacts.FindContactByIdentity(ctx, tenantID, email, phone); err == nil {
		return existing, nil
	}
	displayName := strings.TrimSpace(deref(input.ParticipantName))
	if displayName == "" {
		displayName = strings.TrimSpace(input.ParticipantAddress)
	}
	if displayName == "" && email != nil {
		displayName = strings.Split(*email, "@")[0]
	}
	if displayName == "" && phone != nil {
		displayName = *phone
	}
	if displayName == "" {
		return nil, nil
	}
	return s.contacts.CreateContact(ctx, tenantID, ports.ContactCreateInput{
		DisplayName:    displayName,
		Email:          email,
		Phone:          phone,
		LifecycleStage: domain.LifecycleStageLead,
		Source:         "inbox_auto_capture",
		Tags:           []string{"auto-captured", string(input.Channel)},
		CustomFields: map[string]any{
			"first_seen_channel": input.Channel,
			"first_seen_address": input.ParticipantAddress,
		},
	})
}

func identityFromInbox(input ports.InboxMessageEventInput) (*string, *string) {
	addresses := []string{input.ParticipantAddress, deref(input.Sender), deref(input.Recipient)}
	for _, value := range addresses {
		value = strings.TrimSpace(value)
		if strings.Contains(value, "@") {
			return lowerPtr(&value), nil
		}
	}
	if input.Channel != domain.InboxChannelSMS && input.Channel != domain.InboxChannelWhatsApp {
		return nil, nil
	}
	for _, value := range addresses {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		return &value, nil
	}
	return nil, nil
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
