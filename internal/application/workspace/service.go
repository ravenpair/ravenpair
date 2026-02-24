package workspace

import (
	"context"
	"time"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

type Service struct {
	repo domain.WorkspaceRepository
}

func NewService(repo domain.WorkspaceRepository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name        string
	Description string
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*domain.Workspace, error) {
	now := time.Now()
	w := &domain.Workspace{
		ID:          uid.New(),
		Name:        in.Name,
		Description: in.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Workspace, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]*domain.Workspace, int64, error) {
	return s.repo.List(ctx, limit, offset)
}

type UpdateInput struct {
	ID          string
	Name        string
	Description string
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (*domain.Workspace, error) {
	w, err := s.repo.GetByID(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	w.Name = in.Name
	w.Description = in.Description
	w.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
