package domain

import (
	"time"

	"github.com/google/uuid"
)

type LifecycleStage string

const (
	LifecycleStageLead      LifecycleStage = "lead"
	LifecycleStageQualified LifecycleStage = "qualified"
	LifecycleStageCustomer  LifecycleStage = "customer"
	LifecycleStageVIP       LifecycleStage = "vip"
	LifecycleStageChurned   LifecycleStage = "churned"
	LifecycleStageOther     LifecycleStage = "other"
)

type Contact struct {
	ID              uuid.UUID      `json:"id"`
	TenantID        uuid.UUID      `json:"tenant_id"`
	CompanyID       *uuid.UUID     `json:"company_id,omitempty"`
	FirstName       *string        `json:"first_name,omitempty"`
	LastName        *string        `json:"last_name,omitempty"`
	DisplayName     string         `json:"display_name"`
	Email           *string        `json:"email,omitempty"`
	Phone           *string        `json:"phone,omitempty"`
	Title           *string        `json:"title,omitempty"`
	LifecycleStage  LifecycleStage `json:"lifecycle_stage"`
	Source          string         `json:"source"`
	OwnerUserID     *uuid.UUID     `json:"owner_user_id,omitempty"`
	Language        *string        `json:"language,omitempty"`
	Timezone        *string        `json:"timezone,omitempty"`
	Tags            []string       `json:"tags"`
	CustomFields    map[string]any `json:"custom_fields"`
	LastContactedAt *time.Time     `json:"last_contacted_at,omitempty"`
	LastRepliedAt   *time.Time     `json:"last_replied_at,omitempty"`
	Status          RecordStatus   `json:"status"`
	ArchivedAt      *time.Time     `json:"archived_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}
