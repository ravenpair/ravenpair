# Contributing to RavenPair

Thank you for your interest in contributing to RavenPair!

## Development Setup

1. **Fork and clone** the repository
2. **Install Go 1.23+**
3. **Start infrastructure**: `make docker-up`
4. **Run migrations**: `make migrate-up`
5. **Run tests**: `make test`

## Code Style

- Follow standard Go conventions (`gofmt`, `goimports`)
- Run `make lint` before submitting a PR
- Keep the domain layer (`internal/domain/`) free of external imports
- New features go through the hexagonal port/adapter pattern

## Submitting Changes

1. Create a feature branch: `git checkout -b feat/my-feature`
2. Write tests for new functionality
3. Ensure `make test` and `make lint` pass
4. Open a pull request against `main`

## Building a Plugin

Plugins are independent HTTP services that expose:

- `GET /plugin/manifest` — returns tool definitions
- `POST /plugin/tools/{tool_name}` — executes a tool

See the [plugin development guide](https://github.com/ravenpair/ravenpair-plugins) for a full walkthrough.

### Plugin Manifest Example

```json
{
  "name": "my-plugin",
  "version": "1.0.0",
  "description": "My awesome plugin",
  "tools": [
    {
      "name": "do_thing",
      "description": "Does the thing",
      "input_schema": {
        "type": "object",
        "properties": {
          "input": { "type": "string" }
        },
        "required": ["input"]
      }
    }
  ]
}
```

## Architecture

See [README.md](README.md) for the hexagonal architecture overview.

Key principle: **the domain layer has zero external dependencies**. All I/O happens through port interfaces implemented by adapters.

## Reporting Issues

Use [GitHub Issues](https://github.com/ravenpair/ravenpair/issues) with the appropriate template.
