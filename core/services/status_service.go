package services

import (
	"context"

	"github.com/ranakdinesh/spur-engage/core/ports"
)

type StatusConfig struct {
	PublicBaseURL     string
	AIEnabled         bool
	AutomationEnabled bool
}

type StatusService struct {
	cfg StatusConfig
}

func NewStatusService(cfg StatusConfig) *StatusService {
	return &StatusService{cfg: cfg}
}

func (s *StatusService) GetStatus(_ context.Context) ports.Status {
	return ports.Status{
		Module:            "engage",
		Status:            "ready",
		PublicBaseURL:     s.cfg.PublicBaseURL,
		AIEnabled:         s.cfg.AIEnabled,
		AutomationEnabled: s.cfg.AutomationEnabled,
	}
}
