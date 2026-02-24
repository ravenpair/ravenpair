# RavenPair

> Lean, open-source, self-hosted AI agent orchestration platform.

RavenPair pairs two specialized agents — **Huginn** (planner/thinker) and **Muninn** (retriever/rememberer) — to execute complex, long-running tasks. A React dashboard and a CLI client connect to the server over a REST API and WebSocket.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.23-blue)](go.mod)

## Architecture

```
┌─────────────────────────────────────────┐
│  Clients: ravenpair-cli  /  Dashboard   │
└───────────────────┬─────────────────────┘
                    │ REST + WebSocket
┌───────────────────▼─────────────────────┐
│  RavenPair Server  (this repo)          │
│  GoFiber API  ·  Huginn/Muninn Loop     │
│  pgvector RAG  ·  Plugin System         │
└───────────────────┬─────────────────────┘
                    │
  PostgreSQL+pgvector  ·  NATS/Redis  ·  LiteLLM
```

Hexagonal architecture — domain core has zero external dependencies; outbound adapters implement ports.

## Quickstart

### Prerequisites

- Go 1.23+
- Docker + Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)

### 1. Start infrastructure

```bash
make docker-up
```

Starts: PostgreSQL+pgvector, NATS JetStream, Redis, LiteLLM proxy.

### 2. Configure

```bash
cp config/config.yaml config/config.local.yaml
# Edit config/config.local.yaml — set litellm.api_key and model names
```

### 3. Run migrations

```bash
make migrate-up
```

### 4. Start the server

```bash
make run
# or
go run ./cmd/ravenpair serve --config config/config.local.yaml
```

Server starts on `http://localhost:8080`.

### 5. Create a workspace and submit a task

```bash
# Create workspace
curl -X POST http://localhost:8080/api/v1/workspaces \
  -H "Content-Type: application/json" \
  -d '{"name":"my-workspace","description":"Test workspace"}'

# Submit task (replace <wid> with workspace ID)
curl -X POST http://localhost:8080/api/v1/workspaces/<wid>/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Summarize docs","description":"Summarize the uploaded knowledge base"}'
```

## Configuration

See `config/config.yaml` for all options. Environment variables override file values:

| Env var | Config key |
|---|---|
| `RAVENPAIR_SERVER_PORT` | `server.port` |
| `RAVENPAIR_DATABASE_DSN` | `database.dsn` |
| `RAVENPAIR_LITELLM_API_KEY` | `litellm.api_key` |
| `RAVENPAIR_EVENTBUS_BACKEND` | `eventbus.backend` |

## Plugin System

RavenPair has **zero built-in tools**. All agent capabilities come from plugins.

Register a plugin:
```bash
curl -X POST http://localhost:8080/api/v1/plugins \
  -H "Content-Type: application/json" \
  -d '{"name":"github","base_url":"http://plugin-github:8090","auth_token":"secret"}'
```

Official plugins: [ravenpair/ravenpair-plugins](https://github.com/ravenpair/ravenpair-plugins)

## API Reference

| Method | Path | Description |
|---|---|---|
| GET/POST | `/api/v1/workspaces` | Workspace management |
| GET/POST | `/api/v1/workspaces/:wid/tasks` | Task submit/list |
| GET | `/api/v1/workspaces/:wid/tasks/:id/stream` | SSE status stream |
| WS | `/ws/workspaces/:wid/tasks/:id` | Real-time progress |
| GET/POST | `/api/v1/workspaces/:wid/agents` | Agent management |
| GET/POST | `/api/v1/workspaces/:wid/knowledge` | Knowledge ingestion |
| GET/POST | `/api/v1/plugins` | Plugin registry |

## Development

```bash
make test        # run tests
make lint        # run golangci-lint
make gen-proto   # regenerate gRPC stubs (requires buf)
make tidy        # go mod tidy
```

## Related Repositories

| Repo | Description |
|---|---|
| [ravenpair/ravenpair](https://github.com/ravenpair/ravenpair) | This repo — server |
| [ravenpair/ravenpair-cli](https://github.com/ravenpair/ravenpair-cli) | CLI client |
| [ravenpair/ravenpair-plugins](https://github.com/ravenpair/ravenpair-plugins) | Official plugins |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE) — © 2025 Nexlified
