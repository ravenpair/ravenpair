package task_test

import (
	"context"
	"testing"

	"github.com/ravenpair/ravenpair/internal/application/task"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

// --- mock task repo ---

type mockTaskRepo struct {
	tasks map[string]*domain.Task
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[string]*domain.Task)}
}

func (m *mockTaskRepo) Create(_ context.Context, t *domain.Task) error {
	m.tasks[t.ID] = t
	return nil
}

func (m *mockTaskRepo) GetByID(_ context.Context, id string) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, errs.NotFound("task not found")
	}
	// return a copy so the caller can't mutate the stored value
	cp := *t
	return &cp, nil
}

func (m *mockTaskRepo) ListByWorkspace(_ context.Context, workspaceID string, limit, offset int) ([]*domain.Task, int64, error) {
	var result []*domain.Task
	for _, t := range m.tasks {
		if t.WorkspaceID == workspaceID {
			cp := *t
			result = append(result, &cp)
		}
	}
	return result, int64(len(result)), nil
}

func (m *mockTaskRepo) Update(_ context.Context, t *domain.Task) error {
	if _, ok := m.tasks[t.ID]; !ok {
		return errs.NotFound("task not found")
	}
	cp := *t
	m.tasks[t.ID] = &cp
	return nil
}

func (m *mockTaskRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return errs.NotFound("task not found")
	}
	delete(m.tasks, id)
	return nil
}

// --- mock event bus ---

type mockEventBus struct {
	published []struct{ topic string }
}

func (m *mockEventBus) Publish(_ context.Context, topic string, _ []byte) error {
	m.published = append(m.published, struct{ topic string }{topic})
	return nil
}

func (m *mockEventBus) Subscribe(_ context.Context, _ string, _ ports.HandlerFunc) error {
	return nil
}

func (m *mockEventBus) Close() error { return nil }

// --- tests ---

func TestSubmit_CreatesAndQueuesTask(t *testing.T) {
	repo := newMockTaskRepo()
	bus := &mockEventBus{}
	svc := task.NewService(repo, bus)
	ctx := context.Background()

	submitted, err := svc.Submit(ctx, task.SubmitInput{
		WorkspaceID: "ws-1",
		Title:       "summarise docs",
		Description: "long running task",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if submitted.ID == "" {
		t.Error("expected non-empty task ID")
	}
	// After Submit, task should be in Queued state
	if submitted.Status != domain.TaskStatusQueued {
		t.Errorf("expected status %s, got %s", domain.TaskStatusQueued, submitted.Status)
	}
	// task.submitted event should have been published
	if len(bus.published) == 0 {
		t.Error("expected task.submitted event to be published")
	}
	if bus.published[0].topic != ports.TopicTaskSubmitted {
		t.Errorf("expected topic %s, got %s", ports.TopicTaskSubmitted, bus.published[0].topic)
	}
}

func TestSubmit_DefaultPriority(t *testing.T) {
	svc := task.NewService(newMockTaskRepo(), &mockEventBus{})
	ctx := context.Background()

	submitted, _ := svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-1", Title: "test"})
	if submitted.Priority != domain.TaskPriorityNormal {
		t.Errorf("expected default priority %d, got %d", domain.TaskPriorityNormal, submitted.Priority)
	}
}

func TestCancel_RunningTask(t *testing.T) {
	repo := newMockTaskRepo()
	svc := task.NewService(repo, &mockEventBus{})
	ctx := context.Background()

	submitted, _ := svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-1", Title: "test"})

	// manually advance to Running for the cancel test
	stored := repo.tasks[submitted.ID]
	stored.TransitionTo(domain.TaskStatusRunning)

	cancelled, err := svc.Cancel(ctx, submitted.ID)
	if err != nil {
		t.Fatalf("unexpected error cancelling: %v", err)
	}
	if cancelled.Status != domain.TaskStatusCancelled {
		t.Errorf("expected cancelled status, got %s", cancelled.Status)
	}
}

func TestCancel_CompletedTask_Fails(t *testing.T) {
	repo := newMockTaskRepo()
	svc := task.NewService(repo, &mockEventBus{})
	ctx := context.Background()

	submitted, _ := svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-1", Title: "test"})

	// manually force to Completed
	stored := repo.tasks[submitted.ID]
	stored.TransitionTo(domain.TaskStatusRunning)
	stored.TransitionTo(domain.TaskStatusCompleted)

	_, err := svc.Cancel(ctx, submitted.ID)
	if err == nil {
		t.Fatal("expected error cancelling completed task")
	}
	if !errs.IsValidation(err) {
		t.Errorf("expected Validation error, got: %v", err)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := task.NewService(newMockTaskRepo(), &mockEventBus{})
	_, err := svc.GetByID(context.Background(), "nonexistent")
	if !errs.IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestListByWorkspace(t *testing.T) {
	repo := newMockTaskRepo()
	svc := task.NewService(repo, &mockEventBus{})
	ctx := context.Background()

	svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-1", Title: "task 1"})
	svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-1", Title: "task 2"})
	svc.Submit(ctx, task.SubmitInput{WorkspaceID: "ws-2", Title: "other"})

	list, total, err := svc.ListByWorkspace(ctx, "ws-1", 20, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 {
		t.Errorf("expected 2 tasks for ws-1, got %d", total)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 items, got %d", len(list))
	}
}
