package domain

import (
	"time"

	"github.com/google/uuid"
)

type StageType string

const (
	StageTypeOpen StageType = "open"
	StageTypeWon  StageType = "won"
	StageTypeLost StageType = "lost"
)

type Pipeline struct {
	ID          uuid.UUID       `json:"id"`
	TenantID    uuid.UUID       `json:"tenant_id"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	IsDefault   bool            `json:"is_default"`
	Status      RecordStatus    `json:"status"`
	ArchivedAt  *time.Time      `json:"archived_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Stages      []PipelineStage `json:"stages"`
}

type PipelineStage struct {
	ID            uuid.UUID   `json:"id"`
	TenantID      uuid.UUID   `json:"tenant_id"`
	PipelineID    uuid.UUID   `json:"pipeline_id"`
	Name          string      `json:"name"`
	Order         int         `json:"order"`
	Probability   int         `json:"probability"`
	Color         string      `json:"color"`
	ExpectedDays  int         `json:"expected_days"`
	Type          StageType   `json:"type"`
	AutomationIDs []uuid.UUID `json:"automation_ids"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}
