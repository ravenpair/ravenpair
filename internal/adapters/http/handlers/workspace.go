package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	"github.com/ravenpair/ravenpair/internal/application/workspace"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type WorkspaceHandler struct {
	svc *workspace.Service
}

func NewWorkspaceHandler(svc *workspace.Service) *WorkspaceHandler {
	return &WorkspaceHandler{svc: svc}
}

func (h *WorkspaceHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateWorkspaceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	w, err := h.svc.Create(c.UserContext(), workspace.CreateInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toWorkspaceResponse(w))
}

func (h *WorkspaceHandler) Get(c *fiber.Ctx) error {
	w, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toWorkspaceResponse(w))
}

func (h *WorkspaceHandler) List(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	ws, total, err := h.svc.List(c.UserContext(), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.WorkspaceResponse, len(ws))
	for i, w := range ws {
		items[i] = toWorkspaceResponse(w)
	}
	return c.JSON(dto.WorkspaceListResponse{Items: items, Total: total, Limit: page.Limit, Offset: page.Offset})
}

func (h *WorkspaceHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateWorkspaceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	w, err := h.svc.Update(c.UserContext(), workspace.UpdateInput{
		ID:          c.Params("id"),
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toWorkspaceResponse(w))
}

func (h *WorkspaceHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func toWorkspaceResponse(w *domain.Workspace) *dto.WorkspaceResponse {
	return &dto.WorkspaceResponse{
		ID:          w.ID,
		Name:        w.Name,
		Description: w.Description,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}
}

func respondError(c *fiber.Ctx, err error) error {
	if e, ok := err.(*errs.Error); ok {
		switch e.Kind {
		case errs.KindNotFound:
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": e.Message})
		case errs.KindConflict:
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": e.Message})
		case errs.KindValidation:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": e.Message})
		case errs.KindUnauthorized:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": e.Message})
		}
	}
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
}
