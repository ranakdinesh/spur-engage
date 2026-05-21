package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateAutomationEvent(ctx context.Context, tenantID uuid.UUID, input ports.AutomationEventCreateInput) (*domain.AutomationEvent, error) {
	availableAt := time.Now().UTC()
	if input.AvailableAt != nil {
		availableAt = input.AvailableAt.UTC()
	}
	row, err := s.queries.CreateAutomationEvent(ctx, sqlc.CreateAutomationEventParams{
		ID:             uuid.New(),
		TenantID:       tenantID,
		EventType:      input.EventType,
		AggregateType:  input.AggregateType,
		AggregateID:    input.AggregateID,
		Source:         input.Source,
		IdempotencyKey: input.IdempotencyKey,
		Payload:        rawJSON(input.Payload),
		AvailableAt:    availableAt,
	})
	if err != nil {
		return nil, err
	}
	return mapAutomationEvent(row), nil
}

func (s *Store) ListAutomationEvents(ctx context.Context, tenantID uuid.UUID, opt ports.AutomationEventListOptions) (*ports.ListResult[domain.AutomationEvent], error) {
	rows, err := s.queries.ListAutomationEvents(ctx, sqlc.ListAutomationEventsParams{
		TenantID:    tenantID,
		Status:      opt.Status,
		EventType:   opt.EventType,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.AutomationEvent]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		event, total := mapAutomationEventListRow(row)
		result.Data = append(result.Data, event)
		result.Total = total
	}
	return result, nil
}
