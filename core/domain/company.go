package domain

import (
	"time"

	"github.com/google/uuid"
)

type CompanySize string

const (
	CompanySizeSolo       CompanySize = "solo"
	CompanySizeMicro      CompanySize = "micro"
	CompanySizeSmall      CompanySize = "small"
	CompanySizeMedium     CompanySize = "medium"
	CompanySizeLarge      CompanySize = "large"
	CompanySizeEnterprise CompanySize = "enterprise"
)

type CompanyHealth string

const (
	CompanyHealthUnknown   CompanyHealth = "unknown"
	CompanyHealthExcellent CompanyHealth = "excellent"
	CompanyHealthGood      CompanyHealth = "good"
	CompanyHealthAtRisk    CompanyHealth = "at_risk"
	CompanyHealthChurning  CompanyHealth = "churning"
	CompanyHealthInactive  CompanyHealth = "inactive"
)

type RecordStatus string

const (
	RecordStatusActive   RecordStatus = "active"
	RecordStatusArchived RecordStatus = "archived"
)

type Company struct {
	ID          uuid.UUID      `json:"id"`
	TenantID    uuid.UUID      `json:"tenant_id"`
	Name        string         `json:"name"`
	Domain      *string        `json:"domain,omitempty"`
	Website     *string        `json:"website,omitempty"`
	Industry    *string        `json:"industry,omitempty"`
	Size        *CompanySize   `json:"size,omitempty"`
	Health      CompanyHealth  `json:"health"`
	Phone       *string        `json:"phone,omitempty"`
	Description *string        `json:"description,omitempty"`
	OwnerUserID *uuid.UUID     `json:"owner_user_id,omitempty"`
	Enrichment  map[string]any `json:"enrichment"`
	Tags        []string       `json:"tags"`
	Metadata    map[string]any `json:"metadata"`
	Status      RecordStatus   `json:"status"`
	ArchivedAt  *time.Time     `json:"archived_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
