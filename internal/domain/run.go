package domain

import (
	"context"
	"time"
)

type RunStatus string

const (
	RunStatusStarted   RunStatus = "started"
	RunStatusRunning   RunStatus = "running"
	RunStatusCompleted RunStatus = "completed"
	RunStatusFailed    RunStatus = "failed"
)

type Run struct {
	ID          string
	TaskID      string
	HuginnID    string
	MuninnID    string
	Status      RunStatus
	StartedAt   time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
}

type RunStep struct {
	ID          string
	RunID       string
	StepIndex   int
	AgentRole   AgentRole
	Instruction string
	Result      string
	TokensUsed  int
	DurationMs  int64
	CreatedAt   time.Time
}

type RunRepository interface {
	Create(ctx context.Context, r *Run) error
	GetByID(ctx context.Context, id string) (*Run, error)
	ListByTask(ctx context.Context, taskID string) ([]*Run, error)
	Update(ctx context.Context, r *Run) error
	CreateStep(ctx context.Context, s *RunStep) error
	ListSteps(ctx context.Context, runID string) ([]*RunStep, error)
}
