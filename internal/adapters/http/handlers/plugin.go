package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	pluginsvc "github.com/ravenpair/ravenpair/internal/application/plugin"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type PluginHandler struct {
	svc *pluginsvc.Service
}

func NewPluginHandler(svc *pluginsvc.Service) *PluginHandler {
	return &PluginHandler{svc: svc}
}

func (h *PluginHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterPluginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	p, err := h.svc.Register(c.UserContext(), pluginsvc.RegisterInput{
		Name:      req.Name,
		BaseURL:   req.BaseURL,
		AuthToken: req.AuthToken,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toPluginResponse(p))
}

func (h *PluginHandler) List(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	plugins, total, err := h.svc.List(c.UserContext(), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.PluginResponse, len(plugins))
	for i, p := range plugins {
		items[i] = toPluginResponse(p)
	}
	return c.JSON(fiber.Map{"items": items, "total": total})
}

func (h *PluginHandler) Get(c *fiber.Ctx) error {
	p, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toPluginResponse(p))
}

func (h *PluginHandler) Sync(c *fiber.Ctx) error {
	if err := h.svc.SyncManifest(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PluginHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func toPluginResponse(p *domain.Plugin) *dto.PluginResponse {
	return &dto.PluginResponse{
		ID:      p.ID,
		Name:    p.Name,
		BaseURL: p.BaseURL,
		Version: p.Version,
		Enabled: p.Enabled,
	}
}
