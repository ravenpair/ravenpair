package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

type MemoryRepository struct {
	pool *pgxpool.Pool
}

func NewMemoryRepository(pool *pgxpool.Pool) *MemoryRepository {
	return &MemoryRepository{pool: pool}
}

func (r *MemoryRepository) Create(ctx context.Context, m *domain.Memory) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO memories (id, workspace_id, source_id, task_id, chunk_index, content, embedding, token_count, metadata, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		m.ID, m.WorkspaceID, m.KnowledgeSourceID, m.TaskID, m.ChunkIndex,
		m.Content, pgvector.NewVector(m.Embedding), m.TokenCount, m.Metadata, m.CreatedAt,
	)
	if err != nil {
		return errs.Internal("creating memory", err)
	}
	return nil
}

func (r *MemoryRepository) BulkCreate(ctx context.Context, memories []*domain.Memory) error {
	if len(memories) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, m := range memories {
		batch.Queue(
			`INSERT INTO memories (id, workspace_id, source_id, task_id, chunk_index, content, embedding, token_count, metadata, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			m.ID, m.WorkspaceID, m.KnowledgeSourceID, m.TaskID, m.ChunkIndex,
			m.Content, pgvector.NewVector(m.Embedding), m.TokenCount, m.Metadata, m.CreatedAt,
		)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for range memories {
		if _, err := br.Exec(); err != nil {
			return errs.Internal("bulk inserting memory", err)
		}
	}
	return nil
}

func (r *MemoryRepository) SimilaritySearch(ctx context.Context, workspaceID string, embedding []float32, limit int) ([]*domain.SimilarityResult, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, source_id, task_id, chunk_index, content, embedding, token_count, metadata, created_at,
		        (embedding <=> $1) AS distance
		 FROM memories
		 WHERE workspace_id = $2
		 ORDER BY distance
		 LIMIT $3`,
		pgvector.NewVector(embedding), workspaceID, limit,
	)
	if err != nil {
		return nil, errs.Internal("similarity search", err)
	}
	defer rows.Close()

	var results []*domain.SimilarityResult
	for rows.Next() {
		var m domain.Memory
		var vec pgvector.Vector
		var dist float32
		if err := rows.Scan(&m.ID, &m.WorkspaceID, &m.KnowledgeSourceID, &m.TaskID,
			&m.ChunkIndex, &m.Content, &vec, &m.TokenCount, &m.Metadata, &m.CreatedAt, &dist); err != nil {
			return nil, errs.Internal("scanning memory", err)
		}
		m.Embedding = vec.Slice()
		results = append(results, &domain.SimilarityResult{Memory: &m, Distance: dist})
	}
	return results, nil
}

func (r *MemoryRepository) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Memory, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM memories WHERE workspace_id=$1`, workspaceID).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting memories", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, source_id, task_id, chunk_index, content, embedding, token_count, metadata, created_at
		 FROM memories WHERE workspace_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		workspaceID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing memories", err)
	}
	defer rows.Close()

	var memories []*domain.Memory
	for rows.Next() {
		var m domain.Memory
		var vec pgvector.Vector
		if err := rows.Scan(&m.ID, &m.WorkspaceID, &m.KnowledgeSourceID, &m.TaskID,
			&m.ChunkIndex, &m.Content, &vec, &m.TokenCount, &m.Metadata, &m.CreatedAt); err != nil {
			return nil, 0, errs.Internal("scanning memory", err)
		}
		m.Embedding = vec.Slice()
		memories = append(memories, &m)
	}
	return memories, total, nil
}

func (r *MemoryRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM memories WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting memory", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("memory %s not found", id))
	}
	return nil
}
