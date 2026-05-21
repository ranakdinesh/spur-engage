package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

func (s *Store) GetDashboardSummary(ctx context.Context, tenantID uuid.UUID) (*domain.DashboardSummary, error) {
	row, err := s.queries.GetDashboardSummary(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	generatedAt, ok := row.GeneratedAt.(time.Time)
	if !ok {
		generatedAt = time.Now().UTC()
	}
	return &domain.DashboardSummary{
		GeneratedAt:      generatedAt.UTC().Truncate(time.Microsecond),
		TotalCompanies:   int(row.TotalCompanies),
		TotalContacts:    int(row.TotalContacts),
		NewContacts7Days: int(row.NewContacts7Days),
		OpenDeals:        int(row.OpenDeals),
		OpenDealValue:    row.OpenDealValue,
		StaleDeals:       int(row.StaleDeals),
		OverdueTasks:     int(row.OverdueTasks),
		DueTodayTasks:    int(row.DueTodayTasks),
		UnreadInbox:      int(row.UnreadInbox),
	}, nil
}
