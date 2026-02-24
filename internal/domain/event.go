package domain

import (
	"context"
	"encoding/json"
	"time"
)

type Event struct {
	ID          string
	WorkspaceID string
	EntityType  string
	EntityID    string
	EventType   string
	Payload     json.RawMessage
	OccurredAt  time.Time
}

type EventRepository interface {
	Create(ctx context.Context, e *Event) error
	ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*Event, int64, error)
	ListByEntity(ctx context.Context, entityType, entityID string, limit, offset int) ([]*Event, int64, error)
}
