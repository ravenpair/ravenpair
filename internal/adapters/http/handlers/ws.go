package handlers

import (
	"context"
	"encoding/json"

	"github.com/gofiber/websocket/v2"

	"github.com/ravenpair/ravenpair/internal/ports"
)

// WSHandler streams real-time task progress over WebSocket.
type WSHandler struct {
	eventBus ports.EventBus
}

func NewWSHandler(eventBus ports.EventBus) *WSHandler {
	return &WSHandler{eventBus: eventBus}
}

func (h *WSHandler) TaskProgress(c *websocket.Conn) {
	taskID := c.Params("id")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := make(chan []byte, 32)
	topics := []string{
		ports.TopicTaskStatusChanged,
		ports.TopicRunStepCompleted,
		ports.TopicRunCompleted,
		ports.TopicRunFailed,
	}

	for _, topic := range topics {
		t := topic
		_ = h.eventBus.Subscribe(ctx, t, func(_ context.Context, msg ports.EventBusMessage) error {
			var payload map[string]any
			if err := json.Unmarshal(msg.Payload, &payload); err != nil {
				return nil
			}
			if id, ok := payload["task_id"].(string); ok && id != taskID {
				return nil
			}
			select {
			case ch <- msg.Payload:
			default:
			}
			return nil
		})
	}

	for {
		select {
		case data := <-ch:
			if err := c.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
