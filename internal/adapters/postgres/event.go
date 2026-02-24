package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, e *domain.Event) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO events (id, workspace_id, entity_type, entity_id, event_type, payload, occurred_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		e.ID, e.WorkspaceID, e.EntityType, e.EntityID, e.EventType, e.Payload, e.OccurredAt,
	)
	if err != nil {
		return errs.Internal("creating event", err)
	}
	return nil
}

func (r *EventRepository) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Event, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE workspace_id=$1`, workspaceID).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting events", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, entity_type, entity_id, event_type, payload, occurred_at
		 FROM events WHERE workspace_id=$1 ORDER BY occurred_at DESC LIMIT $2 OFFSET $3`,
		workspaceID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing events", err)
	}
	defer rows.Close()

	events, err := scanEvents(rows)
	return events, total, err
}

func (r *EventRepository) ListByEntity(ctx context.Context, entityType, entityID string, limit, offset int) ([]*domain.Event, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM events WHERE entity_type=$1 AND entity_id=$2`, entityType, entityID,
	).Scan(&total); err != nil {
		return nil, 0, errs.Internal("counting entity events", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, workspace_id, entity_type, entity_id, event_type, payload, occurred_at
		 FROM events WHERE entity_type=$1 AND entity_id=$2 ORDER BY occurred_at DESC LIMIT $3 OFFSET $4`,
		entityType, entityID, limit, offset)
	if err != nil {
		return nil, 0, errs.Internal("listing entity events", err)
	}
	defer rows.Close()

	events, err := scanEvents(rows)
	return events, total, err
}

func scanEvents(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]*domain.Event, error) {
	var events []*domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.WorkspaceID, &e.EntityType, &e.EntityID,
			&e.EventType, &e.Payload, &e.OccurredAt); err != nil {
			return nil, errs.Internal("scanning event", err)
		}
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Internal("iterating events", err)
	}
	return events, nil
}
