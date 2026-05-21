package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type PipelineService struct {
	repo ports.PipelineRepository
}

func NewPipelineService(repo ports.PipelineRepository) *PipelineService {
	return &PipelineService{repo: repo}
}

func (s *PipelineService) EnsureDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.repo.EnsureDefaultPipeline(ctx, tenantID)
}

func (s *PipelineService) GetDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.repo.GetDefaultPipeline(ctx, tenantID)
}

func (s *PipelineService) ListPipelines(ctx context.Context, tenantID uuid.UUID) ([]*domain.Pipeline, error) {
	if tenantID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.repo.ListPipelines(ctx, tenantID)
}
