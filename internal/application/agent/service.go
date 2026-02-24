package agent

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

type Service struct {
	repo domain.AgentRepository
}

func NewService(repo domain.AgentRepository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	WorkspaceID  string
	Role         domain.AgentRole
	Name         string
	ModelID      string
	SystemPrompt string
	Config       json.RawMessage
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*domain.Agent, error) {
	cfg := in.Config
	if cfg == nil {
		cfg = json.RawMessage("{}")
	}
	now := time.Now()
	a := &domain.Agent{
		ID:           uid.New(),
		WorkspaceID:  in.WorkspaceID,
		Role:         in.Role,
		Name:         in.Name,
		ModelID:      in.ModelID,
		SystemPrompt: in.SystemPrompt,
		Config:       cfg,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Agent, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetByWorkspaceAndRole(ctx context.Context, workspaceID string, role domain.AgentRole) (*domain.Agent, error) {
	return s.repo.GetByWorkspaceAndRole(ctx, workspaceID, role)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.Agent, int64, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID, limit, offset)
}

type UpdateInput struct {
	ID           string
	Name         string
	ModelID      string
	SystemPrompt string
	Config       json.RawMessage
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (*domain.Agent, error) {
	a, err := s.repo.GetByID(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	a.Name = in.Name
	a.ModelID = in.ModelID
	a.SystemPrompt = in.SystemPrompt
	if in.Config != nil {
		a.Config = in.Config
	}
	a.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
