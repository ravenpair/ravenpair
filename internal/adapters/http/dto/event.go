package dto

import (
	"encoding/json"
	"time"
)

type EventResponse struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	EntityType  string          `json:"entity_type"`
	EntityID    string          `json:"entity_id"`
	EventType   string          `json:"event_type"`
	Payload     json.RawMessage `json:"payload,omitempty"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

type EventListResponse struct {
	Items  []*EventResponse `json:"items"`
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

type RegisterExternalAgentRequest struct {
	Name        string `json:"name"`
	GRPCAddress string `json:"grpc_address"`
}

type ExternalAgentResponse struct {
	ID           string    `json:"id"`
	WorkspaceID  string    `json:"workspace_id"`
	Name         string    `json:"name"`
	GRPCAddress  string    `json:"grpc_address"`
	Capabilities []string  `json:"capabilities"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RegisterPluginRequest struct {
	Name      string  `json:"name"`
	BaseURL   string  `json:"base_url"`
	AuthToken *string `json:"auth_token,omitempty"`
}

type PluginResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Version string `json:"version"`
	Enabled bool   `json:"enabled"`
}
