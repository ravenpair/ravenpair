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

type WorkspaceRepository struct {
	pool *pgxpool.Pool
}

func NewWorkspaceRepository(pool *pgxpool.Pool) *WorkspaceRepository {
	return &WorkspaceRepository{pool: pool}
}

func (r *WorkspaceRepository) Create(ctx context.Context, w *domain.Workspace) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO workspaces (id, name, description, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		w.ID, w.Name, w.Description, w.CreatedAt, w.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating workspace", err)
	}
	return nil
}

func (r *WorkspaceRepository) GetByID(ctx context.Context, id string) (*domain.Workspace, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, name, description, created_at, updated_at FROM workspaces WHERE id = $1`, id)

	var w domain.Workspace
	if err := row.Scan(&w.ID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("workspace %s not found", id))
		}
		return nil, errs.Internal("getting workspace", err)
	}
	return &w, nil
}

func (r *WorkspaceRepository) List(ctx context.Context, limit, offset int) ([]*domain.Workspace, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM workspaces`).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting workspaces", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, created_at, updated_at FROM workspaces
		 ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing workspaces", err)
	}
	defer rows.Close()

	var ws []*domain.Workspace
	for rows.Next() {
		var w domain.Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, 0, errs.Internal("scanning workspace", err)
		}
		ws = append(ws, &w)
	}
	return ws, total, nil
}

func (r *WorkspaceRepository) Update(ctx context.Context, w *domain.Workspace) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE workspaces SET name=$1, description=$2, updated_at=$3 WHERE id=$4`,
		w.Name, w.Description, w.UpdatedAt, w.ID,
	)
	if err != nil {
		return errs.Internal("updating workspace", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("workspace %s not found", w.ID))
	}
	return nil
}

func (r *WorkspaceRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM workspaces WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting workspace", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("workspace %s not found", id))
	}
	return nil
}
