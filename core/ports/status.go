package ports

import "context"

type Status struct {
	Module            string `json:"module"`
	Status            string `json:"status"`
	PublicBaseURL     string `json:"public_base_url,omitempty"`
	AIEnabled         bool   `json:"ai_enabled"`
	AutomationEnabled bool   `json:"automation_enabled"`
}

type StatusService interface {
	GetStatus(ctx context.Context) Status
}
