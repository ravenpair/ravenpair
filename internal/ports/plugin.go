package ports

import (
	"context"
	"encoding/json"

	"github.com/ravenpair/ravenpair/internal/domain"
)

// ToolExecutor calls a registered plugin's tool endpoint.
type ToolExecutor interface {
	Execute(ctx context.Context, pluginName, toolName string, input json.RawMessage) (json.RawMessage, error)
}

// PluginRegistry manages plugin registration and manifest syncing.
type PluginRegistry interface {
	Register(ctx context.Context, p *domain.Plugin) error
	Get(ctx context.Context, name string) (*domain.Plugin, error)
	ListEnabled(ctx context.Context, workspaceID string) ([]*domain.Plugin, error)
	SyncManifest(ctx context.Context, pluginID string) error
}
