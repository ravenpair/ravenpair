package grpcbridge

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

// Adapter implements ports.AgentRunner using gRPC connections managed by Manager.
// It looks up the agent's gRPC address from the ExternalAgentRepository.
type Adapter struct {
	manager *Manager
	repo    domain.ExternalAgentRepository
}

func NewAdapter(manager *Manager, repo domain.ExternalAgentRepository) *Adapter {
	return &Adapter{manager: manager, repo: repo}
}

func (a *Adapter) GetCapabilities(ctx context.Context, agentID string) ([]string, error) {
	ea, err := a.repo.GetByID(ctx, agentID)
	if err != nil {
		return nil, err
	}
	// If capabilities are cached in DB, return them directly.
	if len(ea.Capabilities) > 0 {
		return ea.Capabilities, nil
	}
	// Otherwise do a live gRPC call (requires generated stubs).
	// For now we return the cached value or empty.
	return ea.Capabilities, nil
}

func (a *Adapter) ExecuteTask(ctx context.Context, agentID string, req ports.TaskRequest) (*ports.TaskResult, error) {
	ea, err := a.repo.GetByID(ctx, agentID)
	if err != nil {
		return nil, err
	}

	pool := a.manager.PoolFor(ea.GRPCAddress)
	conn, err := pool.Get(ctx)
	if err != nil {
		return nil, errs.Internal(fmt.Sprintf("getting connection to agent %s", agentID), err)
	}
	_ = conn
	// TODO: invoke generated ExternalAgentServiceClient.ExecuteTask when stubs are generated.
	// Placeholder implementation:
	metaBytes, _ := json.Marshal(req.Metadata)
	_ = metaBytes
	return &ports.TaskResult{Output: "stub: gRPC stubs not yet generated"}, nil
}

func (a *Adapter) StreamProgress(ctx context.Context, agentID string, req ports.TaskRequest) (<-chan string, error) {
	ch := make(chan string)
	go func() {
		defer close(ch)
		// TODO: implement once generated stubs are available.
		ch <- "stub: streaming not yet implemented"
	}()
	return ch, nil
}
