package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

type pipelineRepoStub struct {
	pipeline *domain.Pipeline
}

func (s pipelineRepoStub) EnsureDefaultPipeline(context.Context, uuid.UUID) (*domain.Pipeline, error) {
	return s.pipeline, nil
}

func (s pipelineRepoStub) GetDefaultPipeline(context.Context, uuid.UUID) (*domain.Pipeline, error) {
	return s.pipeline, nil
}

func (s pipelineRepoStub) ListPipelines(context.Context, uuid.UUID) ([]*domain.Pipeline, error) {
	return []*domain.Pipeline{s.pipeline}, nil
}

func (s pipelineRepoStub) GetPipelineStage(context.Context, uuid.UUID, uuid.UUID) (*domain.PipelineStage, error) {
	return nil, nil
}

func (s pipelineRepoStub) GetFirstOpenStage(context.Context, uuid.UUID, uuid.UUID) (*domain.PipelineStage, error) {
	return nil, nil
}

func TestPipelineServiceRejectsMissingTenant(t *testing.T) {
	service := NewPipelineService(pipelineRepoStub{})
	if _, err := service.EnsureDefaultPipeline(context.Background(), uuid.Nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("EnsureDefaultPipeline() error = %v, want %v", err, ErrInvalidInput)
	}
	if _, err := service.GetDefaultPipeline(context.Background(), uuid.Nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("GetDefaultPipeline() error = %v, want %v", err, ErrInvalidInput)
	}
	if _, err := service.ListPipelines(context.Background(), uuid.Nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("ListPipelines() error = %v, want %v", err, ErrInvalidInput)
	}
}

func TestPipelineServiceReturnsDefaultPipeline(t *testing.T) {
	expected := &domain.Pipeline{ID: uuid.New(), Name: "Sales Pipeline"}
	service := NewPipelineService(pipelineRepoStub{pipeline: expected})
	got, err := service.EnsureDefaultPipeline(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("EnsureDefaultPipeline() error = %v", err)
	}
	if got.ID != expected.ID {
		t.Fatalf("EnsureDefaultPipeline() id = %s, want %s", got.ID, expected.ID)
	}
}
