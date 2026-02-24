package domain

import (
	"context"
	"time"
)

type ExternalAgentStatus string

const (
	ExternalAgentStatusActive   ExternalAgentStatus = "active"
	ExternalAgentStatusInactive ExternalAgentStatus = "inactive"
	ExternalAgentStatusError    ExternalAgentStatus = "error"
)

type ExternalAgent struct {
	ID           string
	WorkspaceID  string
	Name         string
	GRPCAddress  string
	Capabilities []string
	Status       ExternalAgentStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ExternalAgentRepository interface {
	Create(ctx context.Context, ea *ExternalAgent) error
	GetByID(ctx context.Context, id string) (*ExternalAgent, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*ExternalAgent, error)
	Update(ctx context.Context, ea *ExternalAgent) error
	Delete(ctx context.Context, id string) error
}
