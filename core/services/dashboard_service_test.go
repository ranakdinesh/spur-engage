package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

type dashboardRepoStub struct {
	summary *domain.DashboardSummary
	err     error
}

func (s dashboardRepoStub) GetDashboardSummary(context.Context, uuid.UUID) (*domain.DashboardSummary, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.summary, nil
}

func TestDashboardServiceCalculatesAttentionRequired(t *testing.T) {
	service := NewDashboardService(dashboardRepoStub{summary: &domain.DashboardSummary{
		GeneratedAt:  time.Now().UTC(),
		StaleDeals:   2,
		OverdueTasks: 3,
		UnreadInbox:  4,
	}})

	summary, err := service.GetDashboardSummary(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("GetDashboardSummary() error = %v", err)
	}
	if summary.AttentionRequired != 9 {
		t.Fatalf("AttentionRequired = %d, want 9", summary.AttentionRequired)
	}
}

func TestDashboardServiceRejectsMissingTenant(t *testing.T) {
	service := NewDashboardService(dashboardRepoStub{summary: &domain.DashboardSummary{}})
	if _, err := service.GetDashboardSummary(context.Background(), uuid.Nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("GetDashboardSummary() error = %v, want %v", err, ErrInvalidInput)
	}
}
