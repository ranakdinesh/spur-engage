package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type DashboardService struct {
	repo ports.DashboardRepository
}

func NewDashboardService(repo ports.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetDashboardSummary(ctx context.Context, tenantID uuid.UUID) (*domain.DashboardSummary, error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	summary, err := s.repo.GetDashboardSummary(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	summary.AttentionRequired = summary.StaleDeals + summary.OverdueTasks + summary.UnreadInbox
	return summary, nil
}
