package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type TaskService struct {
	tasks ports.TaskRepository
}

func NewTaskService(tasks ports.TaskRepository) *TaskService {
	return &TaskService{tasks: tasks}
}

func (s *TaskService) CreateTask(ctx context.Context, tenantID uuid.UUID, input ports.TaskCreateInput) (*domain.Task, error) {
	title := strings.TrimSpace(input.Title)
	if tenantID == uuid.Nil || title == "" {
		return nil, ErrInvalidInput
	}
	taskType := input.Type
	if taskType == "" {
		taskType = domain.TaskTypeCustom
	}
	priority := input.Priority
	if priority == "" {
		priority = domain.TaskPriorityMedium
	}
	source := input.Source
	if source == "" {
		source = domain.TaskSourceManual
	}
	if input.AIContext == nil {
		input.AIContext = map[string]any{}
	}
	if input.Metadata == nil {
		input.Metadata = map[string]any{}
	}
	now := time.Now().UTC()
	task := &domain.Task{
		ID:               uuid.New(),
		TenantID:         tenantID,
		Title:            title,
		Description:      trimPtr(input.Description),
		Type:             taskType,
		Priority:         priority,
		Status:           domain.TaskStatusPending,
		AssignedToUserID: input.AssignedToUserID,
		CreatedByUserID:  input.CreatedByUserID,
		CompanyID:        input.CompanyID,
		ContactID:        input.ContactID,
		DealID:           input.DealID,
		ParentTaskID:     input.ParentTaskID,
		DueAt:            input.DueAt,
		ReminderAt:       input.ReminderAt,
		Source:           source,
		AIContext:        input.AIContext,
		Metadata:         input.Metadata,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	return s.tasks.CreateTask(ctx, task)
}

func (s *TaskService) GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error) {
	return s.tasks.GetTask(ctx, tenantID, taskID)
}

func (s *TaskService) ListTasks(ctx context.Context, tenantID uuid.UUID, opt ports.TaskListOptions) (*ports.ListResult[domain.Task], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(opt.Status)
	opt.Due = strings.TrimSpace(opt.Due)
	return s.tasks.ListTasks(ctx, tenantID, opt)
}

func (s *TaskService) UpdateTask(ctx context.Context, tenantID, taskID uuid.UUID, input ports.TaskUpdateInput) (*domain.Task, error) {
	task, err := s.tasks.GetTask(ctx, tenantID, taskID)
	if err != nil {
		return nil, err
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return nil, ErrInvalidInput
		}
		task.Title = title
	}
	if input.Description != nil {
		task.Description = trimPtr(input.Description)
	}
	if input.Type != nil {
		task.Type = *input.Type
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	if input.Status != nil {
		task.Status = *input.Status
		if *input.Status == domain.TaskStatusCompleted && task.CompletedAt == nil {
			now := time.Now().UTC()
			task.CompletedAt = &now
		}
	}
	if input.AssignedToUserID != nil {
		task.AssignedToUserID = input.AssignedToUserID
	}
	if input.CompanyID != nil {
		task.CompanyID = input.CompanyID
	}
	if input.ContactID != nil {
		task.ContactID = input.ContactID
	}
	if input.DealID != nil {
		task.DealID = input.DealID
	}
	if input.ParentTaskID != nil {
		task.ParentTaskID = input.ParentTaskID
	}
	if input.DueAt != nil {
		task.DueAt = input.DueAt
	}
	if input.ReminderAt != nil {
		task.ReminderAt = input.ReminderAt
	}
	if input.OutcomeNotes != nil {
		task.OutcomeNotes = trimPtr(input.OutcomeNotes)
	}
	if input.Metadata != nil {
		task.Metadata = input.Metadata
	}
	task.UpdatedAt = time.Now().UTC()
	return s.tasks.UpdateTask(ctx, task)
}

func (s *TaskService) CompleteTask(ctx context.Context, tenantID, taskID uuid.UUID, input ports.TaskCompleteInput) (*domain.Task, error) {
	status := domain.TaskStatusCompleted
	now := time.Now().UTC()
	update := ports.TaskUpdateInput{Status: &status, OutcomeNotes: input.OutcomeNotes}
	task, err := s.UpdateTask(ctx, tenantID, taskID, update)
	if err != nil {
		return nil, err
	}
	task.CompletedAt = &now
	return s.tasks.UpdateTask(ctx, task)
}

func (s *TaskService) CancelTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error) {
	status := domain.TaskStatusCancelled
	return s.UpdateTask(ctx, tenantID, taskID, ports.TaskUpdateInput{Status: &status})
}

func (s *TaskService) ArchiveTask(ctx context.Context, tenantID, taskID uuid.UUID) error {
	return s.tasks.ArchiveTask(ctx, tenantID, taskID)
}
