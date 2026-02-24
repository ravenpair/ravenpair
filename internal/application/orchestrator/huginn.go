package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
)

const maxSteps = 10

// Huginn is the planner/thinker agent.
type Huginn struct {
	agent    *domain.Agent
	llm      ports.LLMClient
	executor ports.ToolExecutor
	registry ports.PluginRegistry
}

func newHuginn(agent *domain.Agent, llm ports.LLMClient, executor ports.ToolExecutor, registry ports.PluginRegistry) *Huginn {
	return &Huginn{
		agent:    agent,
		llm:      llm,
		executor: executor,
		registry: registry,
	}
}

// PlanStep asks the LLM for the next action given the current conversation.
// Returns the assistant response and any tool calls that need to be executed.
func (h *Huginn) PlanStep(ctx context.Context, workspaceID string, messages []ports.Message) (*ports.LLMResponse, error) {
	tools, err := h.buildToolsPayload(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("building tools payload: %w", err)
	}

	// Prepend system prompt
	allMessages := make([]ports.Message, 0, len(messages)+1)
	if h.agent.SystemPrompt != "" {
		allMessages = append(allMessages, ports.Message{Role: "system", Content: h.agent.SystemPrompt})
	}
	allMessages = append(allMessages, messages...)

	resp, err := h.llm.ChatSync(ctx, h.agent.ModelID, allMessages, tools)
	if err != nil {
		return nil, fmt.Errorf("llm chat: %w", err)
	}
	return resp, nil
}

// ExecuteToolCall dispatches a tool call to the plugin runner.
func (h *Huginn) ExecuteToolCall(ctx context.Context, tc ports.ToolCall) (json.RawMessage, error) {
	// Tool name format: "plugin_name__tool_name" (double underscore separator)
	pluginName, toolName, err := parseToolName(tc.Function.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid tool name %q: %w", tc.Function.Name, err)
	}
	input := json.RawMessage(tc.Function.Arguments)
	return h.executor.Execute(ctx, pluginName, toolName, input)
}

func parseToolName(name string) (plugin, tool string, err error) {
	for i := 0; i < len(name)-1; i++ {
		if name[i] == '_' && name[i+1] == '_' {
			return name[:i], name[i+2:], nil
		}
	}
	return "", "", fmt.Errorf("expected format 'plugin__tool'")
}

func (h *Huginn) buildToolsPayload(ctx context.Context, workspaceID string) ([]map[string]any, error) {
	if h.registry == nil {
		return nil, nil
	}
	plugins, err := h.registry.ListEnabled(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	var tools []map[string]any
	for _, p := range plugins {
		for _, t := range p.Tools {
			// OpenAI function-calling format
			tool := map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        p.Name + "__" + t.Name,
					"description": t.Description,
					"parameters":  t.InputSchema,
				},
			}
			tools = append(tools, tool)
		}
	}
	return tools, nil
}
