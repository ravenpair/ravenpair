package ports

import "context"

type TaskRequest struct {
	TaskID      string
	Instruction string
	Metadata    map[string]any
}

type TaskResult struct {
	Output    string
	Artifacts []byte
	Error     *string
}

// AgentRunner is the port for invoking external GPU agents over gRPC.
type AgentRunner interface {
	GetCapabilities(ctx context.Context, agentID string) ([]string, error)
	ExecuteTask(ctx context.Context, agentID string, req TaskRequest) (*TaskResult, error)
	StreamProgress(ctx context.Context, agentID string, req TaskRequest) (<-chan string, error)
}
