# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is an **AccelByte Gaming Services (AGS) Extend Service Extension** app template written in Go. It provides a RESTful web service built on gRPC with a gRPC-Gateway for HTTP/JSON translation. The project is being extended to integrate with Discord (AccelByte Discord Integration - ADI) for syncing player data, roles, achievements, and social features.

## Build and Development Commands

```bash
# Build the Go binary (uses Docker for consistent builds)
make build

# Generate protobuf/gRPC code from .proto files
make proto

# Run the service with Docker Compose
docker compose up --build

# Run locally (requires Go 1.24+, needs .env file configured)
go build -o extend-discord && ./extend-discord
```

## Architecture

### Request Flow
```
HTTP Request → gRPC Gateway (:8000) → gRPC Server (:6565) → Service Implementation
```

### Key Components

**main.go** - Application entry point. Initializes:
- gRPC server with interceptors (auth, logging, metrics)
- gRPC-Gateway HTTP server with Swagger UI
- AccelByte SDK OAuth client authentication
- OpenTelemetry tracing (Zipkin exporter)
- Prometheus metrics endpoint (:8080)

**pkg/proto/service.proto** - Define your gRPC service endpoints here (currently empty placeholder). Each RPC method specifies:
- HTTP routing via `google.api.http` annotations
- Permission requirements via custom `permission.action` and `permission.resource` options
- OpenAPI documentation via `grpc.gateway.protoc_gen_openapiv2.options`

**pkg/service/myService.go** - Implement your gRPC service handlers here (currently empty placeholder). Receives request after auth validation passes.

> **Note:** The gRPC service is currently empty. All Discord integration functionality is implemented via direct HTTP handlers in `main.go` (Discord interactions, admin API, account linking). The gRPC service structure is kept as a placeholder for future endpoints that may benefit from gRPC features like streaming or code generation.

**pkg/common/authServerInterceptor.go** - gRPC interceptor that:
- Extracts `Bearer` token from `Authorization` header
- Validates token against AccelByte IAM
- Checks permissions defined in proto method options

**pkg/storage/storage.go** - Storage interface and CloudSave implementation for persisting data via AccelByte CloudSave service.

### Adding New Endpoints

1. Define RPC method in `pkg/proto/service.proto` with HTTP annotations and permissions
2. Run `make proto` to regenerate Go code
3. Implement the handler in `pkg/service/myService.go`

### Permission System

Permissions are declared per-method in proto files:
```protobuf
rpc MyMethod (Request) returns (Response) {
  option (permission.action) = CREATE;  // CREATE=1, READ=2, UPDATE=4, DELETE=8
  option (permission.resource) = "ADMIN:NAMESPACE:{namespace}:YOUR:RESOURCE";
}
```

The auth interceptor automatically validates these against the caller's access token.

## Environment Configuration

Required environment variables (see `.env.template`):
- `AB_BASE_URL` - AccelByte environment URL
- `AB_CLIENT_ID` / `AB_CLIENT_SECRET` - OAuth client credentials
- `AB_NAMESPACE` - Game namespace
- `BASE_PATH` - URL base path (e.g., `/discord`), must start with `/`
- `PLUGIN_GRPC_SERVER_AUTH_ENABLED` - Set to `false` to disable auth (dev only)

## Ports

- **6565** - gRPC server
- **8000** - HTTP/REST (gRPC-Gateway) with Swagger UI at `/{BASE_PATH}/apidocs/`
- **8080** - Prometheus metrics at `/metrics`

## Discord Integration Plan

This project is being extended to integrate with Discord HTTP API (base URL: `https://discord.com/api/v10`). Key planned features:
- Account linking (AccelByte ↔ Discord OAuth)
- Role sync based on entitlements/achievements
- Slash commands (/link, /profile, /sync)
- Party and guild management
- Presence/status bridging

## Linting

Uses golangci-lint with most linters enabled. Run with:
```bash
golangci-lint run
```

All source files require the AccelByte copyright header.
