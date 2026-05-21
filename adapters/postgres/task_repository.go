package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateTask(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	row, err := s.queries.CreateTask(ctx, sqlc.CreateTaskParams{
		ID:               task.ID,
		TenantID:         task.TenantID,
		Title:            task.Title,
		Description:      task.Description,
		TaskType:         string(task.Type),
		Priority:         string(task.Priority),
		Status:           string(task.Status),
		AssignedToUserID: uuidToPg(task.AssignedToUserID),
		CreatedByUserID:  uuidToPg(task.CreatedByUserID),
		CompanyID:        uuidToPg(task.CompanyID),
		ContactID:        uuidToPg(task.ContactID),
		DealID:           uuidToPg(task.DealID),
		ParentTaskID:     uuidToPg(task.ParentTaskID),
		DueAt:            timeToPgTimestamptz(task.DueAt),
		ReminderAt:       timeToPgTimestamptz(task.ReminderAt),
		CompletedAt:      timeToPgTimestamptz(task.CompletedAt),
		OutcomeNotes:     task.OutcomeNotes,
		Source:           string(task.Source),
		AiContext:        rawJSON(task.AIContext),
		Metadata:         rawJSON(task.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapTask(row), nil
}

func (s *Store) GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error) {
	row, err := s.queries.GetTask(ctx, sqlc.GetTaskParams{TenantID: tenantID, ID: taskID})
	if err != nil {
		return nil, err
	}
	return mapTask(row), nil
}

func (s *Store) GetOpenFollowUpTaskByLeadID(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Task, error) {
	row, err := s.queries.GetOpenFollowUpTaskByLeadID(ctx, sqlc.GetOpenFollowUpTaskByLeadIDParams{
		TenantID: tenantID,
		LeadID:   leadID.String(),
	})
	if err != nil {
		if pgx.ErrNoRows == err {
			return nil, nil
		}
		return nil, err
	}
	return mapTask(row), nil
}

func (s *Store) GetOpenAutomationTaskByLeadStage(ctx context.Context, tenantID, leadID uuid.UUID, automationStage string) (*domain.Task, error) {
	row, err := s.queries.GetOpenAutomationTaskByLeadStage(ctx, sqlc.GetOpenAutomationTaskByLeadStageParams{
		TenantID:        tenantID,
		LeadID:          leadID.String(),
		AutomationStage: automationStage,
	})
	if err != nil {
		if pgx.ErrNoRows == err {
			return nil, nil
		}
		return nil, err
	}
	return mapTask(row), nil
}

func (s *Store) ListTasks(ctx context.Context, tenantID uuid.UUID, opt ports.TaskListOptions) (*ports.ListResult[domain.Task], error) {
	rows, err := s.queries.ListTasks(ctx, sqlc.ListTasksParams{
		TenantID: tenantID,
		Column2:  opt.Status,
		Column3:  "%" + strings.ToLower(opt.Search) + "%",
		Limit:    int32(opt.Limit),
		Offset:   int32(opt.Offset),
		Column6:  opt.Due,
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.Task]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		task, total := mapTaskListRow(row)
		result.Data = append(result.Data, task)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateTask(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	row, err := s.queries.UpdateTask(ctx, sqlc.UpdateTaskParams{
		TenantID:         task.TenantID,
		ID:               task.ID,
		Title:            task.Title,
		Description:      task.Description,
		TaskType:         string(task.Type),
		Priority:         string(task.Priority),
		Status:           string(task.Status),
		AssignedToUserID: uuidToPg(task.AssignedToUserID),
		CreatedByUserID:  uuidToPg(task.CreatedByUserID),
		CompanyID:        uuidToPg(task.CompanyID),
		ContactID:        uuidToPg(task.ContactID),
		DealID:           uuidToPg(task.DealID),
		ParentTaskID:     uuidToPg(task.ParentTaskID),
		DueAt:            timeToPgTimestamptz(task.DueAt),
		ReminderAt:       timeToPgTimestamptz(task.ReminderAt),
		CompletedAt:      timeToPgTimestamptz(task.CompletedAt),
		OutcomeNotes:     task.OutcomeNotes,
		Source:           string(task.Source),
		AiContext:        rawJSON(task.AIContext),
		Metadata:         rawJSON(task.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapTask(row), nil
}

func (s *Store) ArchiveTask(ctx context.Context, tenantID, taskID uuid.UUID) error {
	rows, err := s.queries.ArchiveTask(ctx, sqlc.ArchiveTaskParams{TenantID: tenantID, ID: taskID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
