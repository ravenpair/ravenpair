package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/dto"
	"github.com/ravenpair/ravenpair/internal/application/knowledge"
	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/pagination"
)

type KnowledgeHandler struct {
	svc *knowledge.Service
}

func NewKnowledgeHandler(svc *knowledge.Service) *KnowledgeHandler {
	return &KnowledgeHandler{svc: svc}
}

func (h *KnowledgeHandler) Ingest(c *fiber.Ctx) error {
	var req dto.IngestSourceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ks, err := h.svc.IngestSource(c.UserContext(), knowledge.IngestInput{
		WorkspaceID: c.Params("wid"),
		Name:        req.Name,
		SourceType:  domain.SourceType(req.SourceType),
		URI:         req.URI,
		Content:     req.Content,
	})
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(toKSResponse(ks))
}

func (h *KnowledgeHandler) Get(c *fiber.Ctx) error {
	ks, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(toKSResponse(ks))
}

func (h *KnowledgeHandler) List(c *fiber.Ctx) error {
	page := pagination.New(c.QueryInt("limit", pagination.DefaultLimit), c.QueryInt("offset", 0))
	sources, total, err := h.svc.ListByWorkspace(c.UserContext(), c.Params("wid"), page.Limit, page.Offset)
	if err != nil {
		return respondError(c, err)
	}
	items := make([]*dto.KnowledgeSourceResponse, len(sources))
	for i, s := range sources {
		items[i] = toKSResponse(s)
	}
	return c.JSON(dto.KnowledgeListResponse{Items: items, Total: total, Limit: page.Limit, Offset: page.Offset})
}

func (h *KnowledgeHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return respondError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func toKSResponse(ks *domain.KnowledgeSource) *dto.KnowledgeSourceResponse {
	return &dto.KnowledgeSourceResponse{
		ID:              ks.ID,
		WorkspaceID:     ks.WorkspaceID,
		Name:            ks.Name,
		SourceType:      string(ks.SourceType),
		URI:             ks.URI,
		IngestionStatus: string(ks.IngestionStatus),
		ErrorMsg:        ks.ErrorMsg,
		CreatedAt:       ks.CreatedAt,
		UpdatedAt:       ks.UpdatedAt,
	}
}
