package workspace_test

import (
	"context"
	"testing"

	"github.com/ravenpair/ravenpair/internal/application/workspace"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

// --- mock repo ---

type mockWorkspaceRepo struct {
	workspaces map[string]*domain.Workspace
}

func newMockRepo() *mockWorkspaceRepo {
	return &mockWorkspaceRepo{workspaces: make(map[string]*domain.Workspace)}
}

func (m *mockWorkspaceRepo) Create(_ context.Context, w *domain.Workspace) error {
	m.workspaces[w.ID] = w
	return nil
}

func (m *mockWorkspaceRepo) GetByID(_ context.Context, id string) (*domain.Workspace, error) {
	w, ok := m.workspaces[id]
	if !ok {
		return nil, errs.NotFound("workspace not found")
	}
	return w, nil
}

func (m *mockWorkspaceRepo) List(_ context.Context, limit, offset int) ([]*domain.Workspace, int64, error) {
	result := make([]*domain.Workspace, 0, len(m.workspaces))
	for _, w := range m.workspaces {
		result = append(result, w)
	}
	return result, int64(len(result)), nil
}

func (m *mockWorkspaceRepo) Update(_ context.Context, w *domain.Workspace) error {
	if _, ok := m.workspaces[w.ID]; !ok {
		return errs.NotFound("workspace not found")
	}
	m.workspaces[w.ID] = w
	return nil
}

func (m *mockWorkspaceRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.workspaces[id]; !ok {
		return errs.NotFound("workspace not found")
	}
	delete(m.workspaces, id)
	return nil
}

// --- tests ---

func TestCreate(t *testing.T) {
	svc := workspace.NewService(newMockRepo())
	ctx := context.Background()

	w, err := svc.Create(ctx, workspace.CreateInput{Name: "default", Description: "test ws"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.ID == "" {
		t.Error("expected non-empty ID")
	}
	if w.Name != "default" {
		t.Errorf("expected name 'default', got %q", w.Name)
	}
	if w.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := workspace.NewService(newMockRepo())
	ctx := context.Background()

	_, err := svc.GetByID(ctx, "nonexistent")
	if !errs.IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestUpdate(t *testing.T) {
	repo := newMockRepo()
	svc := workspace.NewService(repo)
	ctx := context.Background()

	w, _ := svc.Create(ctx, workspace.CreateInput{Name: "old name"})

	updated, err := svc.Update(ctx, workspace.UpdateInput{ID: w.ID, Name: "new name", Description: "updated"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Name != "new name" {
		t.Errorf("expected 'new name', got %q", updated.Name)
	}
	if updated.Description != "updated" {
		t.Errorf("expected description 'updated', got %q", updated.Description)
	}
}

func TestDelete(t *testing.T) {
	repo := newMockRepo()
	svc := workspace.NewService(repo)
	ctx := context.Background()

	w, _ := svc.Create(ctx, workspace.CreateInput{Name: "to delete"})
	if err := svc.Delete(ctx, w.ID); err != nil {
		t.Fatalf("unexpected error on delete: %v", err)
	}

	_, err := svc.GetByID(ctx, w.ID)
	if !errs.IsNotFound(err) {
		t.Error("expected workspace to be deleted")
	}
}

func TestList(t *testing.T) {
	repo := newMockRepo()
	svc := workspace.NewService(repo)
	ctx := context.Background()

	svc.Create(ctx, workspace.CreateInput{Name: "ws1"})
	svc.Create(ctx, workspace.CreateInput{Name: "ws2"})

	list, total, err := svc.List(ctx, 20, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 {
		t.Errorf("expected total 2, got %d", total)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 items, got %d", len(list))
	}
}
