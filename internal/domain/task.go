package domain

import (
	"context"
	"encoding/json"
	"time"
)

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusQueued    TaskStatus = "queued"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

type TaskPriority int

const (
	TaskPriorityLow    TaskPriority = 1
	TaskPriorityNormal TaskPriority = 5
	TaskPriorityHigh   TaskPriority = 10
)

type Task struct {
	ID          string
	WorkspaceID string
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	Metadata    json.RawMessage
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (t *Task) CanTransitionTo(next TaskStatus) bool {
	allowed := map[TaskStatus][]TaskStatus{
		TaskStatusPending:   {TaskStatusQueued, TaskStatusCancelled},
		TaskStatusQueued:    {TaskStatusRunning, TaskStatusCancelled},
		TaskStatusRunning:   {TaskStatusCompleted, TaskStatusFailed, TaskStatusCancelled},
		TaskStatusCompleted: {},
		TaskStatusFailed:    {TaskStatusQueued},
		TaskStatusCancelled: {},
	}
	for _, s := range allowed[t.Status] {
		if s == next {
			return true
		}
	}
	return false
}

func (t *Task) TransitionTo(next TaskStatus) bool {
	if !t.CanTransitionTo(next) {
		return false
	}
	t.Status = next
	t.UpdatedAt = time.Now()
	return true
}

type TaskRepository interface {
	Create(ctx context.Context, t *Task) error
	GetByID(ctx context.Context, id string) (*Task, error)
	ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*Task, int64, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id string) error
}
