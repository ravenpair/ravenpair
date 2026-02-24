package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type EventHandler struct {
	repo domain.EventRepository
}

func NewEventHandler(repo domain.EventRepository) *EventHandler {
	return &EventHandler{repo: repo}
}

func (h *EventHandler) ListByWorkspace(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	events, total, err := h.repo.ListByWorkspace(c.UserContext(), c.Params("wid"), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.EventResponse, len(events))
	for i, e := range events {
		items[i] = toEventResponse(e)
	}
	return c.JSON(dto.EventListResponse{Items: items, Total: total, Limit: page.Limit, Offset: page.Offset})
}

func toEventResponse(e *domain.Event) *dto.EventResponse {
	return &dto.EventResponse{
		ID:          e.ID,
		WorkspaceID: e.WorkspaceID,
		EntityType:  e.EntityType,
		EntityID:    e.EntityID,
		EventType:   e.EventType,
		Payload:     e.Payload,
		OccurredAt:  e.OccurredAt,
	}
}
