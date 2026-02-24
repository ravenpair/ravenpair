package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
)

// Muninn handles RAG retrieval and memory write-back.
type Muninn struct {
	agent      *domain.Agent
	memRepo    domain.MemoryRepository
	llm        ports.LLMClient
	embedModel string
}

func newMuninn(agent *domain.Agent, memRepo domain.MemoryRepository, llm ports.LLMClient, embedModel string) *Muninn {
	return &Muninn{
		agent:      agent,
		memRepo:    memRepo,
		llm:        llm,
		embedModel: embedModel,
	}
}

// RetrieveContext embeds the query and returns the top-k most relevant memory chunks.
func (m *Muninn) RetrieveContext(ctx context.Context, workspaceID, query string, topK int) (string, error) {
	embeddings, err := m.llm.Embed(ctx, m.embedModel, []string{query})
	if err != nil {
		return "", fmt.Errorf("embedding query: %w", err)
	}
	if len(embeddings) == 0 {
		return "", nil
	}

	results, err := m.memRepo.SimilaritySearch(ctx, workspaceID, embeddings[0], topK)
	if err != nil {
		return "", fmt.Errorf("similarity search: %w", err)
	}

	if len(results) == 0 {
		return "", nil
	}

	var sb strings.Builder
	sb.WriteString("Relevant context from knowledge base:\n\n")
	for i, r := range results {
		sb.WriteString(fmt.Sprintf("[%d] %s\n\n", i+1, r.Memory.Content))
	}
	return sb.String(), nil
}

// WriteBack stores a new memory chunk produced during task execution.
func (m *Muninn) WriteBack(ctx context.Context, workspaceID string, taskID *string, content string) error {
	embeddings, err := m.llm.Embed(ctx, m.embedModel, []string{content})
	if err != nil {
		return fmt.Errorf("embedding memory: %w", err)
	}
	if len(embeddings) == 0 {
		return nil
	}

	mem := &domain.Memory{
		WorkspaceID: workspaceID,
		TaskID:      taskID,
		ChunkIndex:  0,
		Content:     content,
		Embedding:   embeddings[0],
		TokenCount:  len(content) / 4,
		Metadata:    json.RawMessage("{}"),
	}
	return m.memRepo.Create(ctx, mem)
}
