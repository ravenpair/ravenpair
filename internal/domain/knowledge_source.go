package domain

import (
	"context"
	"time"
)

type SourceType string

const (
	SourceTypeFile SourceType = "file"
	SourceTypeURL  SourceType = "url"
	SourceTypeText SourceType = "text"
)

type IngestionStatus string

const (
	IngestionStatusPending    IngestionStatus = "pending"
	IngestionStatusProcessing IngestionStatus = "processing"
	IngestionStatusCompleted  IngestionStatus = "completed"
	IngestionStatusFailed     IngestionStatus = "failed"
)

type KnowledgeSource struct {
	ID              string
	WorkspaceID     string
	Name            string
	SourceType      SourceType
	URI             string
	IngestionStatus IngestionStatus
	ErrorMsg        *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type KnowledgeSourceRepository interface {
	Create(ctx context.Context, ks *KnowledgeSource) error
	GetByID(ctx context.Context, id string) (*KnowledgeSource, error)
	ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*KnowledgeSource, int64, error)
	Update(ctx context.Context, ks *KnowledgeSource) error
	Delete(ctx context.Context, id string) error
}
