package ports

import (
	"context"
	"time"
)

type EventBusMessage struct {
	ID        string
	Topic     string
	Payload   []byte
	Timestamp time.Time
	Headers   map[string]string
}

type HandlerFunc func(ctx context.Context, msg EventBusMessage) error

// EventBus is the port for publishing and subscribing to domain events.
type EventBus interface {
	Publish(ctx context.Context, topic string, payload []byte) error
	Subscribe(ctx context.Context, topic string, handler HandlerFunc) error
	Close() error
}

// Topic constants used throughout the application.
const (
	TopicTaskSubmitted      = "task.submitted"
	TopicTaskStatusChanged  = "task.status_changed"
	TopicRunStarted         = "run.started"
	TopicRunStepCompleted   = "run.step_completed"
	TopicRunCompleted       = "run.completed"
	TopicRunFailed          = "run.failed"
	TopicKnowledgeIngestReq = "knowledge.ingest_requested"
	TopicKnowledgeIngested  = "knowledge.ingested"
	TopicMemoryIndexed      = "memory.indexed"
)
