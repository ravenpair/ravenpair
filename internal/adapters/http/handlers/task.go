package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	"github.com/ravenpair/ravenpair/internal/application/task"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type TaskHandler struct {
	svc      *task.Service
	eventBus ports.EventBus
}

func NewTaskHandler(svc *task.Service, eventBus ports.EventBus) *TaskHandler {
	return &TaskHandler{svc: svc, eventBus: eventBus}
}

func (h *TaskHandler) Submit(c *fiber.Ctx) error {
	var req dto.SubmitTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	t, err := h.svc.Submit(c.UserContext(), task.SubmitInput{
		WorkspaceID: c.Params("wid"),
		Title:       req.Title,
		Description: req.Description,
		Priority:    domain.TaskPriority(req.Priority),
		Metadata:    req.Metadata,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toTaskResponse(t))
}

func (h *TaskHandler) Get(c *fiber.Ctx) error {
	t, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toTaskResponse(t))
}

func (h *TaskHandler) List(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	tasks, total, err := h.svc.ListByWorkspace(c.UserContext(), c.Params("wid"), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.TaskResponse, len(tasks))
	for i, t := range tasks {
		items[i] = toTaskResponse(t)
	}
	return c.JSON(dto.TaskListResponse{Items: items, Total: total, Limit: page.Limit, Offset: page.Offset})
}

func (h *TaskHandler) Cancel(c *fiber.Ctx) error {
	t, err := h.svc.Cancel(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toTaskResponse(t))
}

// Stream provides a Server-Sent Events stream for task status changes.
func (h *TaskHandler) Stream(c *fiber.Ctx) error {
	taskID := c.Params("id")
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	ctx, cancel := context.WithCancel(c.UserContext())

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer cancel()

		ch := make(chan []byte, 16)
		_ = h.eventBus.Subscribe(ctx, ports.TopicTaskStatusChanged, func(_ context.Context, msg ports.EventBusMessage) error {
			var payload struct {
				TaskID string `json:"task_id"`
				Status string `json:"status"`
			}
			if err := json.Unmarshal(msg.Payload, &payload); err != nil || payload.TaskID != taskID {
				return nil
			}
			select {
			case ch <- msg.Payload:
			default:
			}
			return nil
		})

		for {
			select {
			case data := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", data)
				w.Flush()
			case <-ctx.Done():
				return
			}
		}
	})

	return nil
}

func toTaskResponse(t *domain.Task) *dto.TaskResponse {
	return &dto.TaskResponse{
		ID:          t.ID,
		WorkspaceID: t.WorkspaceID,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		Priority:    int(t.Priority),
		Metadata:    t.Metadata,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}
