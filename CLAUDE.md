# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
make build                  # produces bin/ravenpair
go build ./...              # verify all packages compile

# Run
make run                    # build + serve with config/config.yaml
go run ./cmd/ravenpair serve --config config/config.yaml

# Test
go test ./...               # all tests
go test ./internal/domain/... -run TestTaskStateMachine  # single test

# Lint
make lint                   # golangci-lint run ./...

# Dependencies
GOTOOLCHAIN=local go mod tidy

# Database migrations
make migrate-up             # apply all migrations
make migrate-down           # roll back one migration
make migrate-reset          # drop + re-apply all

# Infrastructure (local dev)
make docker-up              # postgres+pgvector, nats, redis, litellm
make docker-down

# Proto (requires buf)
make gen-proto              # regenerates api/gen/ from api/proto/
```

## Architecture

RavenPair follows **hexagonal architecture** (ports & adapters):

```
inbound adapters → application layer → domain core ← outbound adapters
```

- **`internal/domain/`** — entities and repository port interfaces. Zero external imports. The state machine for `Task` (allowed transitions) lives in `task.go`. `Run` + `RunStep` track each orchestrator execution.
- **`internal/ports/`** — outbound service ports: `LLMClient`, `EventBus`, `AgentRunner`, `PluginRegistry`, `ToolExecutor`. These are the only abstractions application code depends on for I/O.
- **`internal/application/`** — use-case services (workspace, task, agent, knowledge, external_agent, plugin) plus the orchestrator. Services accept port interfaces as constructor arguments — no concrete adapters imported here.
- **`internal/adapters/`** — concrete implementations of all ports, grouped by technology: `postgres/`, `litellm/`, `eventbus/nats/`, `eventbus/redis/`, `grpcbridge/`, `pluginrunner/`, `http/`.
- **`internal/app/app.go`** — the DI root. Instantiates all adapters, injects them into services, wires the HTTP server and starts the orchestrator.
- **`cmd/ravenpair/main.go`** — Cobra entrypoint with two commands: `serve` and `config init`.

### Orchestrator (Huginn/Muninn loop)

`internal/application/orchestrator/` drives the core AI loop:

1. `orchestrator.go` subscribes to `task.submitted` events and spawns a goroutine per task.
2. **Muninn** (`muninn.go`) — embeds the user query via LiteLLM, runs cosine similarity search against `memories` (pgvector), and injects retrieved context as a system message.
3. **Huginn** (`huginn.go`) — calls the LLM with the assembled messages + all enabled plugin tool definitions (OpenAI function-calling format). Tool names use `plugin__tool` convention (double underscore).
4. If the LLM returns tool calls, the orchestrator dispatches them through `ToolExecutor` (→ plugin HTTP endpoint) and feeds results back as tool result messages.
5. Loop continues up to `maxSteps = 10`. Final answer is written back to `memories` via Muninn.

### Plugin System

Plugins are standalone HTTP services. The core fetches `GET /plugin/manifest` on registration and calls `POST /plugin/tools/{name}` when Huginn triggers a tool call. Tool names in LLM context are formatted as `pluginname__toolname`. No plugin code lives in this repo — see `ravenpair/ravenpair-plugins`.

### Event Bus

`ports.EventBus` is selected at startup from config (`eventbus.backend: nats|redis`). Topic constants are defined in `internal/ports/eventbus.go`. The orchestrator, task service, and HTTP SSE/WebSocket handlers all communicate exclusively through these topics.

### Key Conventions

- IDs are UUID v7 (time-ordered) via `pkg/uid.New()`.
- Typed errors (`pkg/errs`) carry a `Kind` (NotFound, Conflict, Validation, Internal, Unauthorized) — HTTP handlers switch on this to pick the right status code.
- The `internal/domain/` layer must never import anything outside the standard library.
- The `go.sum` file is committed. Use `GOTOOLCHAIN=local` prefix when running Go commands (system has Go 1.22.2; go.mod declares `go 1.22`).
- GitHub Actions workflow files (`.github/workflows/`) are blocked by a local security hook — create/edit them manually.
