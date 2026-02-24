package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	extagentsvc "github.com/ravenpair/ravenpair/internal/application/external_agent"
	"github.com/ravenpair/ravenpair/internal/domain"
)

type ExternalAgentHandler struct {
	svc *extagentsvc.Service
}

func NewExternalAgentHandler(svc *extagentsvc.Service) *ExternalAgentHandler {
	return &ExternalAgentHandler{svc: svc}
}

func (h *ExternalAgentHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterExternalAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ea, err := h.svc.Register(c.UserContext(), extagentsvc.RegisterInput{
		WorkspaceID: c.Params("wid"),
		Name:        req.Name,
		GRPCAddress: req.GRPCAddress,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toEAResponse(ea))
}

func (h *ExternalAgentHandler) List(c *fiber.Ctx) error {
	agents, err := h.svc.ListByWorkspace(c.UserContext(), c.Params("wid"))
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.ExternalAgentResponse, len(agents))
	for i, a := range agents {
		items[i] = toEAResponse(a)
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *ExternalAgentHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func toEAResponse(ea *domain.ExternalAgent) *dto.ExternalAgentResponse {
	return &dto.ExternalAgentResponse{
		ID:           ea.ID,
		WorkspaceID:  ea.WorkspaceID,
		Name:         ea.Name,
		GRPCAddress:  ea.GRPCAddress,
		Capabilities: ea.Capabilities,
		Status:       string(ea.Status),
		CreatedAt:    ea.CreatedAt,
		UpdatedAt:    ea.UpdatedAt,
	}
}
