package app

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/ravenpair/ravenpair/internal/adapters/eventbus/nats"
	redisbus "github.com/ravenpair/ravenpair/internal/adapters/eventbus/redis"
	"github.com/ravenpair/ravenpair/internal/adapters/grpcbridge"
	httpAdapter "github.com/ravenpair/ravenpair/internal/adapters/http"
	"github.com/ravenpair/ravenpair/internal/adapters/http/handlers"
	"github.com/ravenpair/ravenpair/internal/adapters/litellm"
	"github.com/ravenpair/ravenpair/internal/adapters/pluginrunner"
	pgadapter "github.com/ravenpair/ravenpair/internal/adapters/postgres"
	agentsvc "github.com/ravenpair/ravenpair/internal/application/agent"
	extagentsvc "github.com/ravenpair/ravenpair/internal/application/external_agent"
	knowsvc "github.com/ravenpair/ravenpair/internal/application/knowledge"
	"github.com/ravenpair/ravenpair/internal/application/orchestrator"
	pluginsvc "github.com/ravenpair/ravenpair/internal/application/plugin"
	tasksvc "github.com/ravenpair/ravenpair/internal/application/task"
	workspacesvc "github.com/ravenpair/ravenpair/internal/application/workspace"
	"github.com/ravenpair/ravenpair/internal/config"
	"github.com/ravenpair/ravenpair/internal/ports"
)

// App holds all wired-up dependencies and the HTTP server.
type App struct {
	cfg    *config.Config
	server interface {
		Listen(addr string) error
		Shutdown() error
	}
	eventBus ports.EventBus
}

// Build wires all adapters and services together, returning a ready App.
func Build(ctx context.Context, cfg *config.Config) (*App, error) {
	// --- Database ---
	pool, err := pgadapter.NewPool(ctx, cfg.Database.DSN, int32(cfg.Database.MaxConnections))
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	log.Info().Msg("database connected")

	// --- Repositories ---
	workspaceRepo := pgadapter.NewWorkspaceRepository(pool)
	agentRepo := pgadapter.NewAgentRepository(pool)
	taskRepo := pgadapter.NewTaskRepository(pool)
	runRepo := pgadapter.NewRunRepository(pool)
	memRepo := pgadapter.NewMemoryRepository(pool)
	ksRepo := pgadapter.NewKnowledgeSourceRepository(pool)
	eaRepo := pgadapter.NewExternalAgentRepository(pool)
	eventRepo := pgadapter.NewEventRepository(pool)
	pluginRepo := pgadapter.NewPluginRepository(pool)

	// --- LLM client ---
	llmClient := litellm.NewClient(cfg.LiteLLM.BaseURL, cfg.LiteLLM.APIKey)

	// --- Event bus ---
	var bus ports.EventBus
	switch cfg.EventBus.Backend {
	case "redis":
		bus = redisbus.New(cfg.EventBus.Redis.Addr, cfg.EventBus.Redis.StreamPrefix)
		log.Info().Msg("event bus: redis streams")
	default:
		bus, err = nats.New(cfg.EventBus.NATS.URL)
		if err != nil {
			return nil, fmt.Errorf("nats: %w", err)
		}
		log.Info().Msg("event bus: nats jetstream")
	}

	// --- gRPC bridge ---
	dialTimeout, _ := time.ParseDuration(cfg.GRPC.DialTimeout)
	if dialTimeout == 0 {
		dialTimeout = 10 * time.Second
	}
	grpcManager := grpcbridge.NewManager(cfg.GRPC.MaxConnectionsPerAgent, dialTimeout)
	grpcAdapter := grpcbridge.NewAdapter(grpcManager, eaRepo)

	// --- Plugin system ---
	pluginRegistry := pluginrunner.NewRegistry(pluginRepo)
	toolExecutor := pluginrunner.NewRunner(pluginRegistry)

	// --- Application services ---
	wsSvc := workspacesvc.NewService(workspaceRepo)
	taskService := tasksvc.NewService(taskRepo, bus)
	agentService := agentsvc.NewService(agentRepo)
	knowledgeService := knowsvc.NewService(ksRepo, memRepo, llmClient, cfg.LiteLLM.DefaultEmbedModel, bus)
	eaService := extagentsvc.NewService(eaRepo, grpcAdapter)
	pluginService := pluginsvc.NewService(pluginRepo, pluginRegistry)

	// --- Orchestrator ---
	orch := orchestrator.New(orchestrator.Config{
		TaskRepo:   taskRepo,
		AgentRepo:  agentRepo,
		RunRepo:    runRepo,
		MemRepo:    memRepo,
		EventBus:   bus,
		LLM:        llmClient,
		Executor:   toolExecutor,
		Registry:   pluginRegistry,
		EmbedModel: cfg.LiteLLM.DefaultEmbedModel,
		ChatModel:  cfg.LiteLLM.DefaultChatModel,
	})
	if err := orch.Start(ctx); err != nil {
		return nil, fmt.Errorf("starting orchestrator: %w", err)
	}
	log.Info().Msg("orchestrator started")

	// --- HTTP handlers ---
	svcs := httpAdapter.Services{
		Workspace:     handlers.NewWorkspaceHandler(wsSvc),
		Task:          handlers.NewTaskHandler(taskService, bus),
		Agent:         handlers.NewAgentHandler(agentService),
		Knowledge:     handlers.NewKnowledgeHandler(knowledgeService),
		ExternalAgent: handlers.NewExternalAgentHandler(eaService),
		Event:         handlers.NewEventHandler(eventRepo),
		Plugin:        handlers.NewPluginHandler(pluginService),
		WS:            handlers.NewWSHandler(bus),
	}

	httpServer := httpAdapter.New(svcs)

	return &App{
		cfg:      cfg,
		server:   httpServer,
		eventBus: bus,
	}, nil
}

// Start begins listening for HTTP connections.
func (a *App) Start() error {
	addr := httpAdapter.ListenAddr(a.cfg.Server.Host, a.cfg.Server.Port)
	log.Info().Str("addr", addr).Msg("server starting")
	return a.server.Listen(addr)
}

// Shutdown gracefully stops the server and event bus.
func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(); err != nil {
		log.Error().Err(err).Msg("server shutdown error")
	}
	return a.eventBus.Close()
}
