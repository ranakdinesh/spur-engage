package domain

import (
	"time"

	"github.com/google/uuid"
)

type DealStatus string

const (
	DealStatusOpen     DealStatus = "open"
	DealStatusWon      DealStatus = "won"
	DealStatusLost     DealStatus = "lost"
	DealStatusArchived DealStatus = "archived"
)

type Deal struct {
	ID                uuid.UUID      `json:"id"`
	TenantID          uuid.UUID      `json:"tenant_id"`
	CompanyID         *uuid.UUID     `json:"company_id,omitempty"`
	PrimaryContactID  *uuid.UUID     `json:"primary_contact_id,omitempty"`
	PipelineID        uuid.UUID      `json:"pipeline_id"`
	StageID           uuid.UUID      `json:"stage_id"`
	OwnerUserID       *uuid.UUID     `json:"owner_user_id,omitempty"`
	Name              string         `json:"name"`
	Description       *string        `json:"description,omitempty"`
	Value             float64        `json:"value"`
	Currency          string         `json:"currency"`
	Status            DealStatus     `json:"status"`
	Probability       *int           `json:"probability,omitempty"`
	ExpectedCloseDate *time.Time     `json:"expected_close_date,omitempty"`
	ActualCloseDate   *time.Time     `json:"actual_close_date,omitempty"`
	LossReason        *string        `json:"loss_reason,omitempty"`
	Source            string         `json:"source"`
	Tags              []string       `json:"tags"`
	CustomFields      map[string]any `json:"custom_fields"`
	LastActivityAt    *time.Time     `json:"last_activity_at,omitempty"`
	ArchivedAt        *time.Time     `json:"archived_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type DealContact struct {
	TenantID  uuid.UUID
	DealID    uuid.UUID
	ContactID uuid.UUID
	Role      string
	CreatedAt time.Time
}

type DealStageHistory struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	DealID          uuid.UUID  `json:"deal_id"`
	FromStageID     *uuid.UUID `json:"from_stage_id,omitempty"`
	ToStageID       uuid.UUID  `json:"to_stage_id"`
	ChangedByUserID *uuid.UUID `json:"changed_by_user_id,omitempty"`
	Reason          string     `json:"reason"`
	CreatedAt       time.Time  `json:"created_at"`
}
