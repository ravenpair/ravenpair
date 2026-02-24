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

type RunRepository struct {
	pool *pgxpool.Pool
}

func NewRunRepository(pool *pgxpool.Pool) *RunRepository {
	return &RunRepository{pool: pool}
}

func (r *RunRepository) Create(ctx context.Context, run *domain.Run) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO runs (id, task_id, huginn_id, muninn_id, status, started_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		run.ID, run.TaskID, run.HuginnID, run.MuninnID, run.Status, run.StartedAt, run.CreatedAt,
	)
	if err != nil {
		return errs.Internal("creating run", err)
	}
	return nil
}

func (r *RunRepository) GetByID(ctx context.Context, id string) (*domain.Run, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, task_id, huginn_id, muninn_id, status, started_at, completed_at, created_at FROM runs WHERE id=$1`, id)
	var run domain.Run
	if err := row.Scan(&run.ID, &run.TaskID, &run.HuginnID, &run.MuninnID,
		&run.Status, &run.StartedAt, &run.CompletedAt, &run.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("run %s not found", id))
		}
		return nil, errs.Internal("getting run", err)
	}
	return &run, nil
}

func (r *RunRepository) ListByTask(ctx context.Context, taskID string) ([]*domain.Run, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, task_id, huginn_id, muninn_id, status, started_at, completed_at, created_at
		 FROM runs WHERE task_id=$1 ORDER BY created_at`, taskID)
	if err != nil {
		return nil, errs.Internal("listing runs", err)
	}
	defer rows.Close()

	var runs []*domain.Run
	for rows.Next() {
		var run domain.Run
		if err := rows.Scan(&run.ID, &run.TaskID, &run.HuginnID, &run.MuninnID,
			&run.Status, &run.StartedAt, &run.CompletedAt, &run.CreatedAt); err != nil {
			return nil, errs.Internal("scanning run", err)
		}
		runs = append(runs, &run)
	}
	return runs, nil
}

func (r *RunRepository) Update(ctx context.Context, run *domain.Run) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE runs SET status=$1, completed_at=$2 WHERE id=$3`,
		run.Status, run.CompletedAt, run.ID,
	)
	if err != nil {
		return errs.Internal("updating run", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("run %s not found", run.ID))
	}
	return nil
}

func (r *RunRepository) CreateStep(ctx context.Context, s *domain.RunStep) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO run_steps (id, run_id, step_index, agent_role, instruction, result, tokens_used, duration_ms, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		s.ID, s.RunID, s.StepIndex, s.AgentRole, s.Instruction, s.Result, s.TokensUsed, s.DurationMs, s.CreatedAt,
	)
	if err != nil {
		return errs.Internal("creating run step", err)
	}
	return nil
}

func (r *RunRepository) ListSteps(ctx context.Context, runID string) ([]*domain.RunStep, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, run_id, step_index, agent_role, instruction, result, tokens_used, duration_ms, created_at
		 FROM run_steps WHERE run_id=$1 ORDER BY step_index`, runID)
	if err != nil {
		return nil, errs.Internal("listing run steps", err)
	}
	defer rows.Close()

	var steps []*domain.RunStep
	for rows.Next() {
		var s domain.RunStep
		if err := rows.Scan(&s.ID, &s.RunID, &s.StepIndex, &s.AgentRole, &s.Instruction,
			&s.Result, &s.TokensUsed, &s.DurationMs, &s.CreatedAt); err != nil {
			return nil, errs.Internal("scanning run step", err)
		}
		steps = append(steps, &s)
	}
	return steps, nil
}
