package domain

import (
	"context"
	"encoding/json"
	"time"
)

type AgentRole string

const (
	AgentRoleHuginn AgentRole = "huginn"
	AgentRoleMuninn AgentRole = "muninn"
)

type Agent struct {
	ID           string
	WorkspaceID  string
	Role         AgentRole
	Name         string
	ModelID      string
	SystemPrompt string
	Config       json.RawMessage
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AgentRepository interface {
	Create(ctx context.Context, a *Agent) error
	GetByID(ctx context.Context, id string) (*Agent, error)
	GetByWorkspaceAndRole(ctx context.Context, workspaceID string, role AgentRole) (*Agent, error)
	ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*Agent, int64, error)
	Update(ctx context.Context, a *Agent) error
	Delete(ctx context.Context, id string) error
}
