package domain

import (
	"time"

	"github.com/google/uuid"
)

type AutomationEventStatus string

const (
	AutomationEventPending    AutomationEventStatus = "pending"
	AutomationEventProcessing AutomationEventStatus = "processing"
	AutomationEventCompleted  AutomationEventStatus = "completed"
	AutomationEventFailed     AutomationEventStatus = "failed"
	AutomationEventCancelled  AutomationEventStatus = "cancelled"
)

const (
	AutomationEventLeadCaptured = "lead.captured"
)

type AutomationEvent struct {
	ID             uuid.UUID             `json:"id"`
	TenantID       uuid.UUID             `json:"tenant_id"`
	EventType      string                `json:"event_type"`
	AggregateType  string                `json:"aggregate_type"`
	AggregateID    uuid.UUID             `json:"aggregate_id"`
	Source         string                `json:"source"`
	IdempotencyKey *string               `json:"idempotency_key,omitempty"`
	Payload        map[string]any        `json:"payload"`
	Status         AutomationEventStatus `json:"status"`
	Attempts       int                   `json:"attempts"`
	AvailableAt    time.Time             `json:"available_at"`
	ProcessedAt    *time.Time            `json:"processed_at,omitempty"`
	LastError      *string               `json:"last_error,omitempty"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}
