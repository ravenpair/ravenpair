package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

type PluginRepository struct {
	pool *pgxpool.Pool
}

func NewPluginRepository(pool *pgxpool.Pool) *PluginRepository {
	return &PluginRepository{pool: pool}
}

func (r *PluginRepository) Create(ctx context.Context, p *domain.Plugin) error {
	toolsJSON, err := json.Marshal(p.Tools)
	if err != nil {
		return errs.Internal("marshaling plugin tools", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO plugins (id, workspace_id, name, base_url, auth_token, version, enabled, official, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		p.ID, p.WorkspaceID, p.Name, p.BaseURL, p.AuthToken, p.Version, p.Enabled, p.Official, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return errs.Internal("creating plugin", err)
	}

	// Insert tool definitions
	for _, t := range p.Tools {
		if err := r.upsertTool(ctx, p.ID, t); err != nil {
			return err
		}
	}
	_ = toolsJSON
	return nil
}

func (r *PluginRepository) upsertTool(ctx context.Context, pluginID string, t domain.ToolDefinition) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tool_definitions (id, plugin_id, name, description, input_schema, output_schema, created_at)
		 VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (plugin_id, name) DO UPDATE
		 SET description=$3, input_schema=$4, output_schema=$5`,
		pluginID, t.Name, t.Description, t.InputSchema, t.OutputSchema,
	)
	return err
}

func (r *PluginRepository) GetByID(ctx context.Context, id string) (*domain.Plugin, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, workspace_id, name, base_url, auth_token, version, enabled, official, created_at, updated_at
		 FROM plugins WHERE id=$1`, id)
	p, err := scanPlugin(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("plugin %s not found", id))
		}
		return nil, errs.Internal("getting plugin", err)
	}
	if err := r.loadTools(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PluginRepository) GetByName(ctx context.Context, name string) (*domain.Plugin, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, workspace_id, name, base_url, auth_token, version, enabled, official, created_at, updated_at
		 FROM plugins WHERE name=$1`, name)
	p, err := scanPlugin(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound(fmt.Sprintf("plugin %s not found", name))
		}
		return nil, errs.Internal("getting plugin by name", err)
	}
	if err := r.loadTools(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PluginRepository) ListEnabled(ctx context.Context, workspaceID string) ([]*domain.Plugin, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, name, base_url, auth_token, version, enabled, official, created_at, updated_at
		 FROM plugins
		 WHERE enabled=true AND (workspace_id IS NULL OR workspace_id=$1)
		 ORDER BY name`,
		workspaceID)
	if err != nil {
		return nil, errs.Internal("listing enabled plugins", err)
	}
	defer rows.Close()
	return r.scanPlugins(ctx, rows)
}

func (r *PluginRepository) List(ctx context.Context, limit, offset int) ([]*domain.Plugin, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM plugins`).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting plugins", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, name, base_url, auth_token, version, enabled, official, created_at, updated_at
		 FROM plugins ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing plugins", err)
	}
	defer rows.Close()

	plugins, err := r.scanPlugins(ctx, rows)
	return plugins, total, err
}

func (r *PluginRepository) Update(ctx context.Context, p *domain.Plugin) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE plugins SET name=$1, base_url=$2, auth_token=$3, version=$4, enabled=$5, updated_at=$6 WHERE id=$7`,
		p.Name, p.BaseURL, p.AuthToken, p.Version, p.Enabled, p.UpdatedAt, p.ID,
	)
	if err != nil {
		return errs.Internal("updating plugin", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("plugin %s not found", p.ID))
	}
	// Sync tools
	for _, t := range p.Tools {
		if err := r.upsertTool(ctx, p.ID, t); err != nil {
			return errs.Internal("upserting tool", err)
		}
	}
	return nil
}

func (r *PluginRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM plugins WHERE id=$1`, id)
	if err != nil {
		return errs.Internal("deleting plugin", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound(fmt.Sprintf("plugin %s not found", id))
	}
	return nil
}

func scanPlugin(row pgx.Row) (*domain.Plugin, error) {
	var p domain.Plugin
	if err := row.Scan(&p.ID, &p.WorkspaceID, &p.Name, &p.BaseURL, &p.AuthToken,
		&p.Version, &p.Enabled, &p.Official, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PluginRepository) loadTools(ctx context.Context, p *domain.Plugin) error {
	rows, err := r.pool.Query(ctx,
		`SELECT name, description, input_schema, output_schema FROM tool_definitions WHERE plugin_id=$1 ORDER BY name`,
		p.ID)
	if err != nil {
		return errs.Internal("loading plugin tools", err)
	}
	defer rows.Close()

	for rows.Next() {
		var t domain.ToolDefinition
		if err := rows.Scan(&t.Name, &t.Description, &t.InputSchema, &t.OutputSchema); err != nil {
			return errs.Internal("scanning tool definition", err)
		}
		p.Tools = append(p.Tools, t)
	}
	return nil
}

func (r *PluginRepository) scanPlugins(ctx context.Context, rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]*domain.Plugin, error) {
	var plugins []*domain.Plugin
	for rows.Next() {
		var p domain.Plugin
		if err := rows.Scan(&p.ID, &p.WorkspaceID, &p.Name, &p.BaseURL, &p.AuthToken,
			&p.Version, &p.Enabled, &p.Official, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, errs.Internal("scanning plugin", err)
		}
		if err := r.loadTools(ctx, &p); err != nil {
			return nil, err
		}
		plugins = append(plugins, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Internal("iterating plugins", err)
	}
	return plugins, nil
}
