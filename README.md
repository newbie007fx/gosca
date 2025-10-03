# Gosca Skeleton

Gosca Skeleton is a minimal Go application template focused on HTTP services. It demonstrates how to structure code for future expansion while keeping third-party adapters modular and swappable.

## Features

- Entry point under `cmd/` that launches the console application using Cobra.
- HTTP server adapter in `platform/infrastructure/httpserver` that hides the underlying router (chi by default) to keep business code decoupled.
- Application HTTP layer under `internal/http` that composes routes and handlers using the shared infrastructure services.
- YAML-based configuration (`config/app.yaml`) loaded via `platform/config` with sensible defaults.

## Project Layout

```
cmd/
  main.go           # Program entry point
  console/serve.go  # Launches the HTTP server
internal/http/
  handlers/         # Request handlers using infrastructure services
  routes/           # Declarative route tree wiring
platform/
  console/          # Cobra command setup
  config/           # YAML configuration loader
  infrastructure/   # Infrastructure adapters (logger, HTTP server)
  validation/       # Configuration validation helpers
```

## Usage

```bash
# Build the application
GOCACHE=$(pwd)/.gocache go build ./...

# Run the HTTP server
GOCACHE=$(pwd)/.gocache go run ./cmd --config config/app.yaml
```

Once running, the sample endpoints are available at:

- `GET /healthz` – health check
- `GET /api/v1/ping` – demo ping response
- `GET /api/v1/echo/{name}` – echoes the supplied `name` path parameter

All responses are JSON and logged through the shared infrastructure logger.

## Configuration

The application reads configuration from a YAML file. A starter file is provided at `config/app.yaml`:

```yaml
appName: gosca-app
http:
  port: 8080
```

Modify the file or pass an alternative path via the `--config` flag.

## Extending the Skeleton

- **Add new routes** by extending `internal/http/routes` and implementing handlers in `internal/http/handlers`.
- **Swap infrastructure** (e.g., different HTTP router) by introducing a new implementation of `platform/infrastructure/httpserver.Server`.
- **Introduce additional transports** (CLI commands, workers) under `internal/` or `platform/` following the same composition approach.

## Testing

Add unit tests under `internal/http/handlers` using `net/http/httptest` to validate responses without spinning up the full server. Integration tests can execute the generated binary with a temporary config to ensure wiring stays intact.
