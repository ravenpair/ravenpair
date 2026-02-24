package ports

import "context"

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type LLMResponse struct {
	Content   string
	ToolCalls []ToolCall
}

// LLMClient is the port for interacting with an LLM via the LiteLLM proxy.
type LLMClient interface {
	// Chat sends messages; if stream=true tokens arrive on the returned channel.
	Chat(ctx context.Context, model string, messages []Message, tools []map[string]any, stream bool) (<-chan string, error)
	// ChatSync returns the full response in one call.
	ChatSync(ctx context.Context, model string, messages []Message, tools []map[string]any) (*LLMResponse, error)
	// Embed returns vector embeddings for the given texts.
	Embed(ctx context.Context, model string, texts []string) ([][]float32, error)
}
