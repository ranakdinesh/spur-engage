package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type AutomationEventService struct {
	events ports.AutomationEventRepository
}

func NewAutomationEventService(events ports.AutomationEventRepository) *AutomationEventService {
	return &AutomationEventService{events: events}
}

func (s *AutomationEventService) ListAutomationEvents(ctx context.Context, tenantID uuid.UUID, opt ports.AutomationEventListOptions) (*ports.ListResult[domain.AutomationEvent], error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(opt.Status)
	opt.EventType = strings.TrimSpace(opt.EventType)
	return s.events.ListAutomationEvents(ctx, tenantID, opt)
}
