package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

type KnowledgeSourceRepository struct {
	pool *pgxpool.Pool
}

func NewKnowledgeSourceRepository(pool *pgxpool.Pool) *KnowledgeSourceRepository {
	return &KnowledgeSourceRepository{pool: pool}
}

const ksCols = `id, workspace_id, name, source_type, uri, ingestion_status, error_msg, created_at, updated_at`

func scanKS(row pgx.Row) (*domain.KnowledgeSource, error) {
	var ks domain.KnowledgeSource
	if err := row.Scan(&ks.ID, &ks.WorkspaceID, &ks.Name, &ks.SourceType,
		&ks.URI, &ks.IngestionStatus, &ks.ErrorMsg, &ks.CreatedAt, &ks.UpdatedAt); err != nil {
		return nil, err
	}
	return &ks, nil
}

func (r *KnowledgeSourceRepository) Create(ctx context.Context, ks *domain.KnowledgeSource) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge_sources (id, workspace_id, name, source_type, uri, ingestion_status, error_msg, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		ks.ID, ks.WorkspaceID, ks.Name, ks.SourceType, ks.URI, ks.IngestionStatus, ks.ErrorMsg, ks.CreatedAt, ks.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating knowledge source", err)
	}
	return nil
}

func (r *KnowledgeSourceRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeSource, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+ksCols+` FROM knowledge_sources WHERE id=$1`, id)
	ks, err := scanKS(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("knowledge source %s not found", id))
		}
		return nil, errs.Internal("getting knowledge source", err)
	}
	return ks, nil
}

func (r *KnowledgeSourceRepository) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.KnowledgeSource, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM knowledge_sources WHERE workspace_id=$1`, workspaceID).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting knowledge sources", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+ksCols+` FROM knowledge_sources WHERE workspace_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		workspaceID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing knowledge sources", err)
	}
	defer rows.Close()

	var sources []*domain.KnowledgeSource
	for rows.Next() {
		ks, err := scanKS(rows)
		if err != nil {
			return nil, 0, errs.Internal("scanning knowledge source", err)
		}
		sources = append(sources, ks)
	}
	return sources, total, nil
}

func (r *KnowledgeSourceRepository) Update(ctx context.Context, ks *domain.KnowledgeSource) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE knowledge_sources SET name=$1, ingestion_status=$2, error_msg=$3, updated_at=$4 WHERE id=$5`,
		ks.Name, ks.IngestionStatus, ks.ErrorMsg, ks.UpdatedAt, ks.ID,
	)
	if err != nil {
		return errs.Internal("updating knowledge source", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("knowledge source %s not found", ks.ID))
	}
	return nil
}

func (r *KnowledgeSourceRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM knowledge_sources WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting knowledge source", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("knowledge source %s not found", id))
	}
	return nil
}
