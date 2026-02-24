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

type ExternalAgentRepository struct {
	pool *pgxpool.Pool
}

func NewExternalAgentRepository(pool *pgxpool.Pool) *ExternalAgentRepository {
	return &ExternalAgentRepository{pool: pool}
}

const eaCols = `id, workspace_id, name, grpc_address, capabilities, status, created_at, updated_at`

func (r *ExternalAgentRepository) Create(ctx context.Context, ea *domain.ExternalAgent) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO external_agents (id, workspace_id, name, grpc_address, capabilities, status, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		ea.ID, ea.WorkspaceID, ea.Name, ea.GRPCAddress, ea.Capabilities, ea.Status, ea.CreatedAt, ea.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating external agent", err)
	}
	return nil
}

func (r *ExternalAgentRepository) GetByID(ctx context.Context, id string) (*domain.ExternalAgent, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+eaCols+` FROM external_agents WHERE id=$1`, id)
	var ea domain.ExternalAgent
	if err := row.Scan(&ea.ID, &ea.WorkspaceID, &ea.Name, &ea.GRPCAddress,
		&ea.Capabilities, &ea.Status, &ea.CreatedAt, &ea.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("external agent %s not found", id))
		}
		return nil, errs.Internal("getting external agent", err)
	}
	return &ea, nil
}

func (r *ExternalAgentRepository) ListByWorkspace(ctx context.Context, workspaceID string) ([]*domain.ExternalAgent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+eaCols+` FROM external_agents WHERE workspace_id=$1 ORDER BY created_at`, workspaceID)
	if err != nil {
		return nil, errs.Internal("listing external agents", err)
	}
	defer rows.Close()

	var agents []*domain.ExternalAgent
	for rows.Next() {
		var ea domain.ExternalAgent
		if err := rows.Scan(&ea.ID, &ea.WorkspaceID, &ea.Name, &ea.GRPCAddress,
			&ea.Capabilities, &ea.Status, &ea.CreatedAt, &ea.UpdatedAt); err != nil {
			return nil, errs.Internal("scanning external agent", err)
		}
		agents = append(agents, &ea)
	}
	return agents, nil
}

func (r *ExternalAgentRepository) Update(ctx context.Context, ea *domain.ExternalAgent) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE external_agents SET name=$1, grpc_address=$2, capabilities=$3, status=$4, updated_at=$5 WHERE id=$6`,
		ea.Name, ea.GRPCAddress, ea.Capabilities, ea.Status, ea.UpdatedAt, ea.ID,
	)
	if err != nil {
		return errs.Internal("updating external agent", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("external agent %s not found", ea.ID))
	}
	return nil
}

func (r *ExternalAgentRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM external_agents WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting external agent", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("external agent %s not found", id))
	}
	return nil
}
