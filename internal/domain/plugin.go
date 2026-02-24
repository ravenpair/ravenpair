package domain

import (
	"context"
	"encoding/json"
	"time"
)

type ToolDefinition struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"input_schema"`
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
}

type Plugin struct {
	ID          string
	WorkspaceID *string
	Name        string
	BaseURL     string
	AuthToken   *string
	Version     string
	Tools       []ToolDefinition
	Enabled     bool
	Official    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PluginRepository interface {
	Create(ctx context.Context, p *Plugin) error
	GetByID(ctx context.Context, id string) (*Plugin, error)
	GetByName(ctx context.Context, name string) (*Plugin, error)
	ListEnabled(ctx context.Context, workspaceID string) ([]*Plugin, error)
	List(ctx context.Context, limit, offset int) ([]*Plugin, int64, error)
	Update(ctx context.Context, p *Plugin) error
	Delete(ctx context.Context, id string) error
}
