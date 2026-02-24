# RavenPair Dashboard

This is a placeholder for the React-based RavenPair dashboard.

The dashboard is a **separate deployment** that communicates with the RavenPair server via its REST API and WebSocket endpoints.

## Development

See the main [ravenpair-frontend](https://github.com/ravenpair/ravenpair-frontend) repository.

## API Integration

The dashboard connects to:
- `GET/POST /api/v1/workspaces` — workspace management
- `GET/POST /api/v1/workspaces/:wid/tasks` — task management
- `WS /ws/workspaces/:wid/tasks/:id` — real-time task progress
