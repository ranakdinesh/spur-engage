package domain

import (
	"time"

	"github.com/google/uuid"
)

type TaskType string

const (
	TaskTypeCall     TaskType = "call"
	TaskTypeEmail    TaskType = "email"
	TaskTypeMeeting  TaskType = "meeting"
	TaskTypeFollowUp TaskType = "follow_up"
	TaskTypeProposal TaskType = "proposal"
	TaskTypeReview   TaskType = "review"
	TaskTypeCustom   TaskType = "custom"
)

type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusArchived   TaskStatus = "archived"
)

type TaskSource string

const (
	TaskSourceManual     TaskSource = "manual"
	TaskSourceAutomation TaskSource = "automation"
	TaskSourceAI         TaskSource = "ai"
)

type Task struct {
	ID               uuid.UUID      `json:"id"`
	TenantID         uuid.UUID      `json:"tenant_id"`
	Title            string         `json:"title"`
	Description      *string        `json:"description,omitempty"`
	Type             TaskType       `json:"task_type"`
	Priority         TaskPriority   `json:"priority"`
	Status           TaskStatus     `json:"status"`
	AssignedToUserID *uuid.UUID     `json:"assigned_to_user_id,omitempty"`
	CreatedByUserID  *uuid.UUID     `json:"created_by_user_id,omitempty"`
	CompanyID        *uuid.UUID     `json:"company_id,omitempty"`
	ContactID        *uuid.UUID     `json:"contact_id,omitempty"`
	DealID           *uuid.UUID     `json:"deal_id,omitempty"`
	ParentTaskID     *uuid.UUID     `json:"parent_task_id,omitempty"`
	DueAt            *time.Time     `json:"due_at,omitempty"`
	ReminderAt       *time.Time     `json:"reminder_at,omitempty"`
	CompletedAt      *time.Time     `json:"completed_at,omitempty"`
	OutcomeNotes     *string        `json:"outcome_notes,omitempty"`
	Source           TaskSource     `json:"source"`
	AIContext        map[string]any `json:"ai_context,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
	ArchivedAt       *time.Time     `json:"archived_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}
