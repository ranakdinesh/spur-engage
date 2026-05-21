package domain

import (
	"time"

	"github.com/google/uuid"
)

type InboxChannel string

const (
	InboxChannelWhatsApp InboxChannel = "whatsapp"
	InboxChannelEmail    InboxChannel = "email"
	InboxChannelSMS      InboxChannel = "sms"
	InboxChannelWeb      InboxChannel = "web"
	InboxChannelOther    InboxChannel = "other"
)

type InboxThreadStatus string

const (
	InboxThreadStatusOpen     InboxThreadStatus = "open"
	InboxThreadStatusPending  InboxThreadStatus = "pending"
	InboxThreadStatusResolved InboxThreadStatus = "resolved"
	InboxThreadStatusClosed   InboxThreadStatus = "closed"
	InboxThreadStatusArchived InboxThreadStatus = "archived"
)

type InboxDirection string

const (
	InboxDirectionInbound  InboxDirection = "inbound"
	InboxDirectionOutbound InboxDirection = "outbound"
)

type InboxThread struct {
	ID                     uuid.UUID         `json:"id"`
	TenantID               uuid.UUID         `json:"tenant_id"`
	Channel                InboxChannel      `json:"channel"`
	ExternalConversationID *string           `json:"external_conversation_id,omitempty"`
	ContactID              *uuid.UUID        `json:"contact_id,omitempty"`
	CompanyID              *uuid.UUID        `json:"company_id,omitempty"`
	DealID                 *uuid.UUID        `json:"deal_id,omitempty"`
	Subject                *string           `json:"subject,omitempty"`
	ParticipantName        *string           `json:"participant_name,omitempty"`
	ParticipantAddress     string            `json:"participant_address"`
	Status                 InboxThreadStatus `json:"status"`
	Priority               TaskPriority      `json:"priority"`
	AssignedToUserID       *uuid.UUID        `json:"assigned_to_user_id,omitempty"`
	LastMessagePreview     *string           `json:"last_message_preview,omitempty"`
	LastMessageAt          *time.Time        `json:"last_message_at,omitempty"`
	UnreadCount            int               `json:"unread_count"`
	Metadata               map[string]any    `json:"metadata,omitempty"`
	ArchivedAt             *time.Time        `json:"archived_at,omitempty"`
	CreatedAt              time.Time         `json:"created_at"`
	UpdatedAt              time.Time         `json:"updated_at"`
}

type InboxMessage struct {
	ID                uuid.UUID      `json:"id"`
	TenantID          uuid.UUID      `json:"tenant_id"`
	ThreadID          uuid.UUID      `json:"thread_id"`
	ExternalMessageID *string        `json:"external_message_id,omitempty"`
	Direction         InboxDirection `json:"direction"`
	Channel           InboxChannel   `json:"channel"`
	Sender            *string        `json:"sender,omitempty"`
	Recipient         *string        `json:"recipient,omitempty"`
	MessageType       string         `json:"message_type"`
	TextBody          *string        `json:"text_body,omitempty"`
	MediaURL          *string        `json:"media_url,omitempty"`
	Provider          *string        `json:"provider,omitempty"`
	ProviderStatus    *string        `json:"provider_status,omitempty"`
	OccurredAt        time.Time      `json:"occurred_at"`
	Metadata          map[string]any `json:"metadata,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
}
