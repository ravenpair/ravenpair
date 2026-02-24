package dto

import "time"

type IngestSourceRequest struct {
	Name       string `json:"name"`
	SourceType string `json:"source_type"`
	URI        string `json:"uri,omitempty"`
	Content    string `json:"content,omitempty"`
}

type KnowledgeSourceResponse struct {
	ID              string    `json:"id"`
	WorkspaceID     string    `json:"workspace_id"`
	Name            string    `json:"name"`
	SourceType      string    `json:"source_type"`
	URI             string    `json:"uri"`
	IngestionStatus string    `json:"ingestion_status"`
	ErrorMsg        *string   `json:"error_msg,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type KnowledgeListResponse struct {
	Items  []*KnowledgeSourceResponse `json:"items"`
	Total  int64                      `json:"total"`
	Limit  int                        `json:"limit"`
	Offset int                        `json:"offset"`
}
