package domain

import (
	"context"
	"time"
)

type Workspace struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type WorkspaceRepository interface {
	Create(ctx context.Context, w *Workspace) error
	GetByID(ctx context.Context, id string) (*Workspace, error)
	List(ctx context.Context, limit, offset int) ([]*Workspace, int64, error)
	Update(ctx context.Context, w *Workspace) error
	Delete(ctx context.Context, id string) error
}
