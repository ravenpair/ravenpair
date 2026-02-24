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

type AgentRepository struct {
	pool *pgxpool.Pool
}

func NewAgentRepository(pool *pgxpool.Pool) *AgentRepository {
	return &AgentRepository{pool: pool}
}

const agentCols = `id, workspace_id, role, name, model_id, system_prompt, config, created_at, updated_at`

func scanAgent(row pgx.Row) (*domain.Agent, error) {
	var a domain.Agent
	if err := row.Scan(&a.ID, &a.WorkspaceID, &a.Role, &a.Name, &a.ModelID,
		&a.SystemPrompt, &a.Config, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AgentRepository) Create(ctx context.Context, a *domain.Agent) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO agents (id, workspace_id, role, name, model_id, system_prompt, config, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		a.ID, a.WorkspaceID, a.Role, a.Name, a.ModelID, a.SystemPrompt, a.Config, a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating agent", err)
	}
	return nil
}

func (r *AgentRepository) GetByID(ctx context.Context, id string) (*domain.Agent, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+agentCols+` FROM agents WHERE id=$1`, id)
	a, err := scanAgent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("agent %s not found", id))
		}
		return nil, errs.Internal("getting agent", err)
	}
	return a, nil
}

func (r *AgentRepository) GetByWorkspaceAndRole(ctx context.Context, workspaceID string, role domain.AgentRole) (*domain.Agent, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+agentCols+` FROM agents WHERE workspace_id=$1 AND role=$2`, workspaceID, role)
	a, err := scanAgent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("agent with role %s not found in workspace %s", role, workspaceID))
		}
		return nil, errs.Internal("getting agent by role", err)
	}
	return a, nil
}

func (r *AgentRepository) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Agent, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM agents WHERE workspace_id=$1`, workspaceID).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting agents", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+agentCols+` FROM agents WHERE workspace_id=$1 ORDER BY created_at LIMIT $2 OFFSET $3`,
		workspaceID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing agents", err)
	}
	defer rows.Close()

	var agents []*domain.Agent
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, 0, errs.Internal("scanning agent", err)
		}
		agents = append(agents, a)
	}
	return agents, total, nil
}

func (r *AgentRepository) Update(ctx context.Context, a *domain.Agent) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE agents SET name=$1, model_id=$2, system_prompt=$3, config=$4, updated_at=$5 WHERE id=$6`,
		a.Name, a.ModelID, a.SystemPrompt, a.Config, a.UpdatedAt, a.ID,
	)
	if err != nil {
		return errs.Internal("updating agent", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("agent %s not found", a.ID))
	}
	return nil
}

func (r *AgentRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM agents WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting agent", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("agent %s not found", id))
	}
	return nil
}
