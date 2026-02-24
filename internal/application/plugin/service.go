package plugin

import (
	"context"
	"time"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

type Service struct {
	repo     domain.PluginRepository
	registry ports.PluginRegistry
}

func NewService(repo domain.PluginRepository, registry ports.PluginRegistry) *Service {
	return &Service{repo: repo, registry: registry}
}

type RegisterInput struct {
	WorkspaceID *string
	Name        string
	BaseURL     string
	AuthToken   *string
	Official    bool
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*domain.Plugin, error) {
	now := time.Now()
	p := &domain.Plugin{
		ID:          uid.New(),
		WorkspaceID: in.WorkspaceID,
		Name:        in.Name,
		BaseURL:     in.BaseURL,
		AuthToken:   in.AuthToken,
		Enabled:     true,
		Official:    in.Official,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.registry.Register(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Plugin, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]*domain.Plugin, int64, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) ListEnabled(ctx context.Context, workspaceID string) ([]*domain.Plugin, error) {
	return s.repo.ListEnabled(ctx, workspaceID)
}

func (s *Service) SyncManifest(ctx context.Context, id string) error {
	return s.registry.SyncManifest(ctx, id)
}

func (s *Service) SetEnabled(ctx context.Context, id string, enabled bool) (*domain.Plugin, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Enabled = enabled
	p.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
