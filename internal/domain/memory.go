package domain

import (
	"context"
	"encoding/json"
	"time"
)

type Memory struct {
	ID                string
	WorkspaceID       string
	KnowledgeSourceID *string
	TaskID            *string
	ChunkIndex        int
	Content           string
	Embedding         []float32
	TokenCount        int
	Metadata          json.RawMessage
	CreatedAt         time.Time
}

type SimilarityResult struct {
	Memory   *Memory
	Distance float32
}

type MemoryRepository interface {
	Create(ctx context.Context, m *Memory) error
	BulkCreate(ctx context.Context, memories []*Memory) error
	SimilaritySearch(ctx context.Context, workspaceID string, embedding []float32, limit int) ([]*SimilarityResult, error)
	ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*Memory, int64, error)
	Delete(ctx context.Context, id string) error
}
