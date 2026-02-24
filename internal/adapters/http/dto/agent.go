package dto

import (
	"encoding/json"
	"time"
)

type CreateAgentRequest struct {
	Role         string          `json:"role"`
	Name         string          `json:"name"`
	ModelID      string          `json:"model_id"`
	SystemPrompt string          `json:"system_prompt"`
	Config       json.RawMessage `json:"config,omitempty"`
}

type AgentResponse struct {
	ID           string          `json:"id"`
	WorkspaceID  string          `json:"workspace_id"`
	Role         string          `json:"role"`
	Name         string          `json:"name"`
	ModelID      string          `json:"model_id"`
	SystemPrompt string          `json:"system_prompt"`
	Config       json.RawMessage `json:"config,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type AgentListResponse struct {
	Items  []*AgentResponse `json:"items"`
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}
