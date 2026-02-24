package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	agentsvc "github.com/ravenpair/ravenpair/internal/application/agent"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type AgentHandler struct {
	svc *agentsvc.Service
}

func NewAgentHandler(svc *agentsvc.Service) *AgentHandler {
	return &AgentHandler{svc: svc}
}

func (h *AgentHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	a, err := h.svc.Create(c.UserContext(), agentsvc.CreateInput{
		WorkspaceID:  c.Params("wid"),
		Role:         domain.AgentRole(req.Role),
		Name:         req.Name,
		ModelID:      req.ModelID,
		SystemPrompt: req.SystemPrompt,
		Config:       req.Config,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toAgentResponse(a))
}

func (h *AgentHandler) Get(c *fiber.Ctx) error {
	a, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toAgentResponse(a))
}

func (h *AgentHandler) List(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	agents, total, err := h.svc.ListByWorkspace(c.UserContext(), c.Params("wid"), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.AgentResponse, len(agents))
	for i, a := range agents {
		items[i] = toAgentResponse(a)
	}
	return c.JSON(dto.AgentListResponse{Items: items, Total: total, Limit: page.Limit, Offset: page.Offset})
}

func (h *AgentHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func toAgentResponse(a *domain.Agent) *dto.AgentResponse {
	return &dto.AgentResponse{
		ID:           a.ID,
		WorkspaceID:  a.WorkspaceID,
		Role:         string(a.Role),
		Name:         a.Name,
		ModelID:      a.ModelID,
		SystemPrompt: a.SystemPrompt,
		Config:       a.Config,
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}
