package task

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/errs"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

type Service struct {
	repo     domain.TaskRepository
	eventBus ports.EventBus
}

func NewService(repo domain.TaskRepository, eventBus ports.EventBus) *Service {
	return &Service{repo: repo, eventBus: eventBus}
}

type SubmitInput struct {
	WorkspaceID string
	Title       string
	Description string
	Priority    domain.TaskPriority
	Metadata    json.RawMessage
}

// TaskSubmittedPayload is published on task.submitted.
type TaskSubmittedPayload struct {
	TaskID      string `json:"task_id"`
	WorkspaceID string `json:"workspace_id"`
}

func (s *Service) Submit(ctx context.Context, in SubmitInput) (*domain.Task, error) {
	priority := in.Priority
	if priority == 0 {
		priority = domain.TaskPriorityNormal
	}
	metadata := in.Metadata
	if metadata == nil {
		metadata = json.RawMessage("{}")
	}

	now := time.Now()
	t := &domain.Task{
		ID:          uid.New(),
		WorkspaceID: in.WorkspaceID,
		Title:       in.Title,
		Description: in.Description,
		Status:      domain.TaskStatusPending,
		Priority:    priority,
		Metadata:    metadata,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}

	// Transition to queued and publish event
	t.TransitionTo(domain.TaskStatusQueued)
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}

	payload, _ := json.Marshal(TaskSubmittedPayload{TaskID: t.ID, WorkspaceID: t.WorkspaceID})
	if err := s.eventBus.Publish(ctx, ports.TopicTaskSubmitted, payload); err != nil {
		// Non-fatal: task is created, just the event failed
		_ = err
	}

	return t, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Task, int64, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID, limit, offset)
}

func (s *Service) Cancel(ctx context.Context, id string) (*domain.Task, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !t.TransitionTo(domain.TaskStatusCancelled) {
		return nil, errs.Validation("task cannot be cancelled from status: " + string(t.Status))
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) (*domain.Task, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !t.TransitionTo(status) {
		return nil, errs.Validation("invalid status transition from " + string(t.Status) + " to " + string(status))
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}

	type statusChangedPayload struct {
		TaskID string `json:"task_id"`
		Status string `json:"status"`
	}
	payload, _ := json.Marshal(statusChangedPayload{TaskID: t.ID, Status: string(t.Status)})
	_ = s.eventBus.Publish(ctx, ports.TopicTaskStatusChanged, payload)

	return t, nil
}
