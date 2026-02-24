package http

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberws "github.com/gofiber/websocket/v2"

	"github.com/ravenpair/ravenpair/internal/adapters/http/handlers"
	"github.com/ravenpair/ravenpair/internal/adapters/http/middleware"
)

// Services bundles all handler dependencies.
type Services struct {
	Workspace     *handlers.WorkspaceHandler
	Task          *handlers.TaskHandler
	Agent         *handlers.AgentHandler
	Knowledge     *handlers.KnowledgeHandler
	ExternalAgent *handlers.ExternalAgentHandler
	Event         *handlers.EventHandler
	Plugin        *handlers.PluginHandler
	WS            *handlers.WSHandler
}

// New creates and configures a Fiber application with all routes mounted.
func New(svcs Services) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Global middleware
	app.Use(middleware.Recover())
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Request-ID",
		AllowMethods: "GET, POST, PATCH, DELETE, OPTIONS",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")

	// Workspaces
	w := api.Group("/workspaces")
	w.Post("/", svcs.Workspace.Create)
	w.Get("/", svcs.Workspace.List)
	w.Get("/:id", svcs.Workspace.Get)
	w.Patch("/:id", svcs.Workspace.Update)
	w.Delete("/:id", svcs.Workspace.Delete)

	// Tasks
	w.Post("/:wid/tasks", svcs.Task.Submit)
	w.Get("/:wid/tasks", svcs.Task.List)
	w.Get("/:wid/tasks/:id", svcs.Task.Get)
	w.Patch("/:wid/tasks/:id/cancel", svcs.Task.Cancel)
	w.Get("/:wid/tasks/:id/stream", svcs.Task.Stream)

	// Agents
	w.Post("/:wid/agents", svcs.Agent.Create)
	w.Get("/:wid/agents", svcs.Agent.List)
	w.Get("/:wid/agents/:id", svcs.Agent.Get)
	w.Delete("/:wid/agents/:id", svcs.Agent.Delete)

	// Knowledge sources
	w.Post("/:wid/knowledge", svcs.Knowledge.Ingest)
	w.Get("/:wid/knowledge", svcs.Knowledge.List)
	w.Get("/:wid/knowledge/:id", svcs.Knowledge.Get)
	w.Delete("/:wid/knowledge/:id", svcs.Knowledge.Delete)

	// External agents
	w.Post("/:wid/external-agents", svcs.ExternalAgent.Register)
	w.Get("/:wid/external-agents", svcs.ExternalAgent.List)
	w.Delete("/:wid/external-agents/:id", svcs.ExternalAgent.Delete)

	// Events
	w.Get("/:wid/events", svcs.Event.ListByWorkspace)

	// Plugins (server-wide)
	p := api.Group("/plugins")
	p.Post("/", svcs.Plugin.Register)
	p.Get("/", svcs.Plugin.List)
	p.Get("/:id", svcs.Plugin.Get)
	p.Post("/:id/sync", svcs.Plugin.Sync)
	p.Delete("/:id", svcs.Plugin.Delete)

	// WebSocket
	app.Use("/ws", func(c *fiber.Ctx) error {
		if fiberws.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/workspaces/:wid/tasks/:id", fiberws.New(svcs.WS.TaskProgress))

	return app
}

// ListenAddr returns the formatted listen address.
func ListenAddr(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}
