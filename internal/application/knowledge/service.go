package knowledge

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

const (
	defaultChunkSize    = 512  // tokens (approximated by char count / 4)
	defaultChunkOverlap = 64
)

type Service struct {
	ksRepo    domain.KnowledgeSourceRepository
	memRepo   domain.MemoryRepository
	llm       ports.LLMClient
	embedModel string
	eventBus  ports.EventBus
}

func NewService(
	ksRepo domain.KnowledgeSourceRepository,
	memRepo domain.MemoryRepository,
	llm ports.LLMClient,
	embedModel string,
	eventBus ports.EventBus,
) *Service {
	return &Service{
		ksRepo:     ksRepo,
		memRepo:    memRepo,
		llm:        llm,
		embedModel: embedModel,
		eventBus:   eventBus,
	}
}

type IngestInput struct {
	WorkspaceID string
	Name        string
	SourceType  domain.SourceType
	URI         string
	Content     string // for SourceTypeText
}

// IngestSource creates a KnowledgeSource record, chunks the content,
// embeds it, and stores vectors in the memories table.
func (s *Service) IngestSource(ctx context.Context, in IngestInput) (*domain.KnowledgeSource, error) {
	now := time.Now()
	ks := &domain.KnowledgeSource{
		ID:              uid.New(),
		WorkspaceID:     in.WorkspaceID,
		Name:            in.Name,
		SourceType:      in.SourceType,
		URI:             in.URI,
		IngestionStatus: domain.IngestionStatusPending,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.ksRepo.Create(ctx, ks); err != nil {
		return nil, err
	}

	// Publish ingest request and process inline (for simplicity; a worker could consume this)
	payload, _ := json.Marshal(map[string]string{"source_id": ks.ID})
	_ = s.eventBus.Publish(ctx, ports.TopicKnowledgeIngestReq, payload)

	go s.processIngestion(context.Background(), ks, in.Content)

	return ks, nil
}

func (s *Service) processIngestion(ctx context.Context, ks *domain.KnowledgeSource, content string) {
	ks.IngestionStatus = domain.IngestionStatusProcessing
	ks.UpdatedAt = time.Now()
	_ = s.ksRepo.Update(ctx, ks)

	chunks := chunkText(content, defaultChunkSize, defaultChunkOverlap)
	if len(chunks) == 0 {
		errMsg := "no content to ingest"
		ks.IngestionStatus = domain.IngestionStatusFailed
		ks.ErrorMsg = &errMsg
		ks.UpdatedAt = time.Now()
		_ = s.ksRepo.Update(ctx, ks)
		return
	}

	// Embed in batches of 20
	batchSize := 20
	var memories []*domain.Memory
	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		batch := chunks[i:end]

		embeddings, err := s.llm.Embed(ctx, s.embedModel, batch)
		if err != nil {
			errMsg := err.Error()
			ks.IngestionStatus = domain.IngestionStatusFailed
			ks.ErrorMsg = &errMsg
			ks.UpdatedAt = time.Now()
			_ = s.ksRepo.Update(ctx, ks)
			return
		}

		for j, chunk := range batch {
			memories = append(memories, &domain.Memory{
				ID:                uid.New(),
				WorkspaceID:       ks.WorkspaceID,
				KnowledgeSourceID: &ks.ID,
				ChunkIndex:        i + j,
				Content:           chunk,
				Embedding:         embeddings[j],
				TokenCount:        estimateTokens(chunk),
				Metadata:          json.RawMessage("{}"),
				CreatedAt:         time.Now(),
			})
		}
	}

	if err := s.memRepo.BulkCreate(ctx, memories); err != nil {
		errMsg := err.Error()
		ks.IngestionStatus = domain.IngestionStatusFailed
		ks.ErrorMsg = &errMsg
	} else {
		ks.IngestionStatus = domain.IngestionStatusCompleted
	}
	ks.UpdatedAt = time.Now()
	_ = s.ksRepo.Update(ctx, ks)

	payload, _ := json.Marshal(map[string]any{"source_id": ks.ID, "chunk_count": len(memories)})
	_ = s.eventBus.Publish(ctx, ports.TopicKnowledgeIngested, payload)
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.KnowledgeSource, error) {
	return s.ksRepo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string, limit, offset int) ([]*domain.KnowledgeSource, int64, error) {
	return s.ksRepo.ListByWorkspace(ctx, workspaceID, limit, offset)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.ksRepo.Delete(ctx, id)
}

// chunkText splits text into overlapping chunks of approximately chunkSize tokens.
func chunkText(text string, chunkSize, overlap int) []string {
	// Approximate: 1 token ≈ 4 characters
	charChunk := chunkSize * 4
	charOverlap := overlap * 4

	if utf8.RuneCountInString(text) <= charChunk {
		if strings.TrimSpace(text) == "" {
			return nil
		}
		return []string{text}
	}

	runes := []rune(text)
	var chunks []string
	start := 0
	for start < len(runes) {
		end := start + charChunk
		if end > len(runes) {
			end = len(runes)
		}
		chunk := string(runes[start:end])
		if strings.TrimSpace(chunk) != "" {
			chunks = append(chunks, chunk)
		}
		start += charChunk - charOverlap
	}
	return chunks
}

func estimateTokens(text string) int {
	return utf8.RuneCountInString(text) / 4
}
