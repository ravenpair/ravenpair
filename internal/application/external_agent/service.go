package external_agent

import (
	"context"
	"time"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

type Service struct {
	repo   domain.ExternalAgentRepository
	runner ports.AgentRunner
}

func NewService(repo domain.ExternalAgentRepository, runner ports.AgentRunner) *Service {
	return &Service{repo: repo, runner: runner}
}

type RegisterInput struct {
	WorkspaceID string
	Name        string
	GRPCAddress string
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*domain.ExternalAgent, error) {
	now := time.Now()
	ea := &domain.ExternalAgent{
		ID:          uid.New(),
		WorkspaceID: in.WorkspaceID,
		Name:        in.Name,
		GRPCAddress: in.GRPCAddress,
		Status:      domain.ExternalAgentStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Fetch capabilities via gRPC
	caps, err := s.runner.GetCapabilities(ctx, ea.ID)
	if err == nil {
		ea.Capabilities = caps
	}

	if err := s.repo.Create(ctx, ea); err != nil {
		return nil, err
	}
	return ea, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.ExternalAgent, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string) ([]*domain.ExternalAgent, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// PingAll checks health of all agents in a workspace and updates their status.
func (s *Service) PingAll(ctx context.Context, workspaceID string) error {
	agents, err := s.repo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return err
	}
	for _, ea := range agents {
		_, err := s.runner.GetCapabilities(ctx, ea.ID)
		if err != nil {
			ea.Status = domain.ExternalAgentStatusError
		} else {
			ea.Status = domain.ExternalAgentStatusActive
		}
		ea.UpdatedAt = time.Now()
		_ = s.repo.Update(ctx, ea)
	}
	return nil
}
