package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type DealService struct {
	deals     ports.DealRepository
	pipelines ports.PipelineRepository
}

func NewDealService(deals ports.DealRepository, pipelines ports.PipelineRepository) *DealService {
	return &DealService{deals: deals, pipelines: pipelines}
}

func (s *DealService) CreateDeal(ctx context.Context, tenantID uuid.UUID, input ports.DealCreateInput) (*domain.Deal, error) {
	name := strings.TrimSpace(input.Name)
	if tenantID == uuid.Nil || name == "" || input.Value < 0 {
		return nil, ErrInvalidInput
	}
	pipelineID, stageID, err := s.resolvePipelineAndStage(ctx, tenantID, input.PipelineID, input.StageID)
	if err != nil {
		return nil, err
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "INR"
	}
	source := strings.TrimSpace(input.Source)
	if source == "" {
		source = "manual"
	}
	customFields := input.CustomFields
	if customFields == nil {
		customFields = map[string]any{}
	}
	now := time.Now().UTC()
	deal := &domain.Deal{
		ID:                uuid.New(),
		TenantID:          tenantID,
		CompanyID:         input.CompanyID,
		PrimaryContactID:  input.PrimaryContactID,
		PipelineID:        pipelineID,
		StageID:           stageID,
		OwnerUserID:       input.OwnerUserID,
		Name:              name,
		Description:       trimPtr(input.Description),
		Value:             input.Value,
		Currency:          currency,
		Status:            domain.DealStatusOpen,
		Probability:       input.Probability,
		ExpectedCloseDate: input.ExpectedCloseDate,
		Source:            source,
		Tags:              input.Tags,
		CustomFields:      customFields,
		LastActivityAt:    &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	return s.deals.CreateDeal(ctx, deal, input.OwnerUserID, "created")
}

func (s *DealService) GetDeal(ctx context.Context, tenantID, dealID uuid.UUID) (*domain.Deal, error) {
	return s.deals.GetDeal(ctx, tenantID, dealID)
}

func (s *DealService) ListDeals(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.Deal], error) {
	normalizeListOptions(&opt)
	return s.deals.ListDeals(ctx, tenantID, opt)
}

func (s *DealService) UpdateDeal(ctx context.Context, tenantID, dealID uuid.UUID, input ports.DealUpdateInput) (*domain.Deal, error) {
	deal, err := s.deals.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return nil, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		deal.Name = name
	}
	if input.Value != nil {
		if *input.Value < 0 {
			return nil, ErrInvalidInput
		}
		deal.Value = *input.Value
	}
	if input.Currency != nil {
		currency := strings.ToUpper(strings.TrimSpace(*input.Currency))
		if currency != "" {
			deal.Currency = currency
		}
	}
	if input.CompanyID != nil {
		deal.CompanyID = input.CompanyID
	}
	if input.PrimaryContactID != nil {
		deal.PrimaryContactID = input.PrimaryContactID
	}
	if input.OwnerUserID != nil {
		deal.OwnerUserID = input.OwnerUserID
	}
	if input.Description != nil {
		deal.Description = trimPtr(input.Description)
	}
	if input.Probability != nil {
		deal.Probability = input.Probability
	}
	if input.ExpectedCloseDate != nil {
		deal.ExpectedCloseDate = input.ExpectedCloseDate
	}
	if input.Source != nil {
		source := strings.TrimSpace(*input.Source)
		if source != "" {
			deal.Source = source
		}
	}
	if input.Tags != nil {
		deal.Tags = input.Tags
	}
	if input.CustomFields != nil {
		deal.CustomFields = input.CustomFields
	}
	deal.UpdatedAt = time.Now().UTC()
	return s.deals.UpdateDeal(ctx, deal)
}

func (s *DealService) MoveDealStage(ctx context.Context, tenantID, dealID uuid.UUID, input ports.DealMoveInput) (*domain.Deal, error) {
	if input.StageID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	deal, err := s.deals.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return nil, err
	}
	stage, err := s.pipelines.GetPipelineStage(ctx, tenantID, input.StageID)
	if err != nil {
		return nil, err
	}
	if stage.PipelineID != deal.PipelineID {
		return nil, ErrInvalidInput
	}
	return s.deals.MoveDealStage(ctx, tenantID, dealID, input.StageID, input.ChangedByUserID, strings.TrimSpace(input.Reason))
}

func (s *DealService) MarkDealWon(ctx context.Context, tenantID, dealID uuid.UUID, changedByUserID *uuid.UUID) (*domain.Deal, error) {
	deal, err := s.deals.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return nil, err
	}
	stage, err := s.findStageType(ctx, tenantID, deal.PipelineID, domain.StageTypeWon)
	if err != nil {
		return nil, err
	}
	moved, err := s.deals.MoveDealStage(ctx, tenantID, dealID, stage.ID, changedByUserID, "won")
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	moved.Status = domain.DealStatusWon
	moved.ActualCloseDate = &now
	return s.deals.UpdateDeal(ctx, moved)
}

func (s *DealService) MarkDealLost(ctx context.Context, tenantID, dealID uuid.UUID, input ports.DealLostInput) (*domain.Deal, error) {
	deal, err := s.deals.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return nil, err
	}
	stage, err := s.findStageType(ctx, tenantID, deal.PipelineID, domain.StageTypeLost)
	if err != nil {
		return nil, err
	}
	moved, err := s.deals.MoveDealStage(ctx, tenantID, dealID, stage.ID, input.ChangedByUserID, "lost")
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	reason := strings.TrimSpace(input.LossReason)
	moved.Status = domain.DealStatusLost
	moved.ActualCloseDate = &now
	moved.LossReason = &reason
	return s.deals.UpdateDeal(ctx, moved)
}

func (s *DealService) ArchiveDeal(ctx context.Context, tenantID, dealID uuid.UUID) error {
	return s.deals.ArchiveDeal(ctx, tenantID, dealID)
}

func (s *DealService) ListDealStageHistory(ctx context.Context, tenantID, dealID uuid.UUID) ([]*domain.DealStageHistory, error) {
	return s.deals.ListDealStageHistory(ctx, tenantID, dealID)
}

func (s *DealService) resolvePipelineAndStage(ctx context.Context, tenantID uuid.UUID, pipelineID, stageID *uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	pipeline, err := s.pipelines.EnsureDefaultPipeline(ctx, tenantID)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	selectedPipelineID := pipeline.ID
	if pipelineID != nil && *pipelineID != uuid.Nil {
		selectedPipelineID = *pipelineID
	}
	if stageID != nil && *stageID != uuid.Nil {
		stage, err := s.pipelines.GetPipelineStage(ctx, tenantID, *stageID)
		if err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		return stage.PipelineID, stage.ID, nil
	}
	stage, err := s.pipelines.GetFirstOpenStage(ctx, tenantID, selectedPipelineID)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return selectedPipelineID, stage.ID, nil
}

func (s *DealService) findStageType(ctx context.Context, tenantID, pipelineID uuid.UUID, stageType domain.StageType) (*domain.PipelineStage, error) {
	pipelines, err := s.pipelines.ListPipelines(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, pipeline := range pipelines {
		if pipeline.ID != pipelineID {
			continue
		}
		for _, stage := range pipeline.Stages {
			if stage.Type == stageType {
				return &stage, nil
			}
		}
	}
	return nil, ErrInvalidInput
}
