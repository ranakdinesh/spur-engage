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

func (s *Store) EnsureDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error) {
	if pipeline, err := s.GetDefaultPipeline(ctx, tenantID); err == nil {
		return pipeline, nil
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	description := "Default sales pipeline for leads, opportunities, and customer follow-up."
	pipeline, err := qtx.UpsertDefaultPipeline(ctx, sqlc.UpsertDefaultPipelineParams{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Description: &description,
	})
	if err != nil {
		return nil, err
	}

	defaultStages := []domain.PipelineStage{
		{Name: "New Lead", Order: 10, Probability: 10, Color: "#588368", ExpectedDays: 2, Type: domain.StageTypeOpen},
		{Name: "Qualified", Order: 20, Probability: 25, Color: "#4cbfd8", ExpectedDays: 5, Type: domain.StageTypeOpen},
		{Name: "Proposal", Order: 30, Probability: 50, Color: "#f25a29", ExpectedDays: 7, Type: domain.StageTypeOpen},
		{Name: "Negotiation", Order: 40, Probability: 75, Color: "#162531", ExpectedDays: 10, Type: domain.StageTypeOpen},
		{Name: "Won", Order: 90, Probability: 100, Color: "#58c36b", ExpectedDays: 0, Type: domain.StageTypeWon},
		{Name: "Lost", Order: 100, Probability: 0, Color: "#e0442e", ExpectedDays: 0, Type: domain.StageTypeLost},
	}
	for _, stage := range defaultStages {
		if err := qtx.UpsertPipelineStage(ctx, sqlc.UpsertPipelineStageParams{
			ID:           uuid.New(),
			TenantID:     tenantID,
			PipelineID:   pipeline.ID,
			Name:         stage.Name,
			StageOrder:   int32(stage.Order),
			Probability:  int32(stage.Probability),
			Color:        stage.Color,
			ExpectedDays: int32(stage.ExpectedDays),
			StageType:    string(stage.Type),
		}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetDefaultPipeline(ctx, tenantID)
}

func (s *Store) GetDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error) {
	row, err := s.queries.GetDefaultPipeline(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	pipeline := mapPipeline(row)
	stages, err := s.listPipelineStages(ctx, tenantID, pipeline.ID)
	if err != nil {
		return nil, err
	}
	pipeline.Stages = stages
	return pipeline, nil
}

func (s *Store) ListPipelines(ctx context.Context, tenantID uuid.UUID) ([]*domain.Pipeline, error) {
	rows, err := s.queries.ListPipelines(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	pipelines := make([]*domain.Pipeline, 0, len(rows))
	for _, row := range rows {
		pipeline := mapPipeline(row)
		stages, err := s.listPipelineStages(ctx, tenantID, pipeline.ID)
		if err != nil {
			return nil, err
		}
		pipeline.Stages = stages
		pipelines = append(pipelines, pipeline)
	}
	return pipelines, nil
}

func (s *Store) GetPipelineStage(ctx context.Context, tenantID, stageID uuid.UUID) (*domain.PipelineStage, error) {
	row, err := s.queries.GetPipelineStage(ctx, sqlc.GetPipelineStageParams{TenantID: tenantID, ID: stageID})
	if err != nil {
		return nil, err
	}
	return mapPipelineStage(row), nil
}

func (s *Store) GetFirstOpenStage(ctx context.Context, tenantID, pipelineID uuid.UUID) (*domain.PipelineStage, error) {
	row, err := s.queries.GetFirstOpenStage(ctx, sqlc.GetFirstOpenStageParams{TenantID: tenantID, PipelineID: pipelineID})
	if err != nil {
		return nil, err
	}
	return mapPipelineStage(row), nil
}

func (s *Store) CreateDeal(ctx context.Context, deal *domain.Deal, changedByUserID *uuid.UUID, reason string) (*domain.Deal, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	row, err := qtx.CreateDeal(ctx, sqlc.CreateDealParams{
		ID:                deal.ID,
		TenantID:          deal.TenantID,
		CompanyID:         uuidToPg(deal.CompanyID),
		PrimaryContactID:  uuidToPg(deal.PrimaryContactID),
		PipelineID:        deal.PipelineID,
		StageID:           deal.StageID,
		OwnerUserID:       uuidToPg(deal.OwnerUserID),
		Name:              deal.Name,
		Description:       deal.Description,
		Value:             numericFromFloat(deal.Value),
		Currency:          deal.Currency,
		Status:            string(deal.Status),
		Probability:       intToInt32Ptr(deal.Probability),
		ExpectedCloseDate: timeToPgDate(deal.ExpectedCloseDate),
		ActualCloseDate:   timeToPgDate(deal.ActualCloseDate),
		LossReason:        deal.LossReason,
		Source:            deal.Source,
		Tags:              deal.Tags,
		CustomFields:      rawJSON(deal.CustomFields),
		LastActivityAt:    timeToPgTimestamptz(deal.LastActivityAt),
	})
	if err != nil {
		return nil, err
	}
	if err := qtx.InsertDealStageHistory(ctx, sqlc.InsertDealStageHistoryParams{
		ID:              uuid.New(),
		TenantID:        deal.TenantID,
		DealID:          deal.ID,
		FromStageID:     uuidToPg(nil),
		ToStageID:       deal.StageID,
		ChangedByUserID: uuidToPg(changedByUserID),
		Reason:          reason,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return mapCreateDealRow(row), nil
}

func (s *Store) GetDeal(ctx context.Context, tenantID, dealID uuid.UUID) (*domain.Deal, error) {
	row, err := s.queries.GetDeal(ctx, sqlc.GetDealParams{TenantID: tenantID, ID: dealID})
	if err != nil {
		return nil, err
	}
	return mapGetDealRow(row), nil
}

func (s *Store) ListDeals(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Deal], error) {
	rows, err := s.queries.ListDeals(ctx, sqlc.ListDealsParams{
		TenantID:    tenantID,
		Search:      "%" + strings.ToLower(opt.Search) + "%",
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.Deal]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		deal, total := mapListDealsRow(row)
		result.Data = append(result.Data, deal)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateDeal(ctx context.Context, deal *domain.Deal) (*domain.Deal, error) {
	row, err := s.queries.UpdateDeal(ctx, sqlc.UpdateDealParams{
		TenantID:          deal.TenantID,
		ID:                deal.ID,
		CompanyID:         uuidToPg(deal.CompanyID),
		PrimaryContactID:  uuidToPg(deal.PrimaryContactID),
		OwnerUserID:       uuidToPg(deal.OwnerUserID),
		Name:              deal.Name,
		Description:       deal.Description,
		Value:             numericFromFloat(deal.Value),
		Currency:          deal.Currency,
		Status:            string(deal.Status),
		Probability:       intToInt32Ptr(deal.Probability),
		ExpectedCloseDate: timeToPgDate(deal.ExpectedCloseDate),
		ActualCloseDate:   timeToPgDate(deal.ActualCloseDate),
		LossReason:        deal.LossReason,
		Source:            deal.Source,
		Tags:              deal.Tags,
		CustomFields:      rawJSON(deal.CustomFields),
		LastActivityAt:    timeToPgTimestamptz(deal.LastActivityAt),
	})
	if err != nil {
		return nil, err
	}
	return mapUpdateDealRow(row), nil
}

func (s *Store) MoveDealStage(ctx context.Context, tenantID, dealID, stageID uuid.UUID, changedByUserID *uuid.UUID, reason string) (*domain.Deal, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	fromStageID, err := qtx.GetDealStageForUpdate(ctx, sqlc.GetDealStageForUpdateParams{TenantID: tenantID, ID: dealID})
	if err != nil {
		return nil, err
	}
	row, err := qtx.UpdateDealStage(ctx, sqlc.UpdateDealStageParams{TenantID: tenantID, ID: dealID, StageID: stageID})
	if err != nil {
		return nil, err
	}
	if err := qtx.InsertDealStageHistory(ctx, sqlc.InsertDealStageHistoryParams{
		ID:              uuid.New(),
		TenantID:        tenantID,
		DealID:          dealID,
		FromStageID:     uuidToPg(&fromStageID),
		ToStageID:       stageID,
		ChangedByUserID: uuidToPg(changedByUserID),
		Reason:          reason,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return mapUpdateDealStageRow(row), nil
}

func (s *Store) ArchiveDeal(ctx context.Context, tenantID, dealID uuid.UUID) error {
	rows, err := s.queries.ArchiveDeal(ctx, sqlc.ArchiveDealParams{TenantID: tenantID, ID: dealID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) ListDealStageHistory(ctx context.Context, tenantID, dealID uuid.UUID) ([]*domain.DealStageHistory, error) {
	rows, err := s.queries.ListDealStageHistory(ctx, sqlc.ListDealStageHistoryParams{TenantID: tenantID, DealID: dealID})
	if err != nil {
		return nil, err
	}
	history := make([]*domain.DealStageHistory, 0, len(rows))
	for _, row := range rows {
		history = append(history, mapDealStageHistory(row))
	}
	return history, nil
}

func (s *Store) listPipelineStages(ctx context.Context, tenantID, pipelineID uuid.UUID) ([]domain.PipelineStage, error) {
	rows, err := s.queries.ListPipelineStages(ctx, sqlc.ListPipelineStagesParams{TenantID: tenantID, PipelineID: pipelineID})
	if err != nil {
		return nil, err
	}
	stages := make([]domain.PipelineStage, 0, len(rows))
	for _, row := range rows {
		stages = append(stages, *mapPipelineStage(row))
	}
	return stages, nil
}
