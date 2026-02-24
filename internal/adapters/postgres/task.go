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

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

const taskCols = `id, workspace_id, title, description, status, priority, metadata, created_at, updated_at`

func scanTask(row pgx.Row) (*domain.Task, error) {
	var t domain.Task
	if err := row.Scan(&t.ID, &t.WorkspaceID, &t.Title, &t.Description,
		&t.Status, &t.Priority, &t.Metadata, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TaskRepository) Create(ctx context.Context, t *domain.Task) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tasks (id, workspace_id, title, description, status, priority, metadata, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		t.ID, t.WorkspaceID, t.Title, t.Description, t.Status, t.Priority, t.Metadata, t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating task", err)
	}
	return nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+taskCols+` FROM tasks WHERE id=$1`, id)
	t, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("task %s not found", id))
		}
		return nil, errs.Internal("getting task", err)
	}
	return t, nil
}

func (r *TaskRepository) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Task, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE workspace_id=$1`, workspaceID).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting tasks", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+taskCols+` FROM tasks WHERE workspace_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		workspaceID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing tasks", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, errs.Internal("scanning task", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, total, nil
}

func (r *TaskRepository) Update(ctx context.Context, t *domain.Task) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE tasks SET title=$1, description=$2, status=$3, priority=$4, metadata=$5, updated_at=$6 WHERE id=$7`,
		t.Title, t.Description, t.Status, t.Priority, t.Metadata, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return errs.Internal("updating task", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("task %s not found", t.ID))
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting task", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("task %s not found", id))
	}
	return nil
}
