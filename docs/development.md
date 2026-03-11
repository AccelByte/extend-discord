# Development

## Dev Container Setup

The recommended development environment uses VS Code Dev Containers or GitHub Codespaces.

1. Open the project in VS Code
2. Install the "Dev Containers" extension
3. Click "Reopen in Container" when prompted
4. All dependencies (Go, protoc, npm) are pre-installed

## Local Development Without Containers

### Prerequisites

- Go 1.24+
- Node.js 18+ and npm
- Protocol Buffers compiler (protoc)
- golangci-lint

### Setup

1. Copy environment template:
   ```bash
   cp .env.template .env
   ```

2. Configure `.env` with your credentials

3. Install web dependencies:
   ```bash
   make web-install
   ```

4. Build and run:
   ```bash
   docker compose up --build
   ```

## Build Commands

| Command | Description |
|---------|-------------|
| `make build` | Build Go binary (uses Docker for consistent builds) |
| `make proto` | Generate gRPC code from `.proto` files |
| `make web-install` | Install npm dependencies for admin panel |
| `make web-build` | Build admin panel frontend |
| `make web-dev` | Run admin panel in development mode |

## Project Structure

```
.
├── main.go                    # Application entry point
├── pkg/
│   ├── admin/                 # Admin panel handlers
│   ├── ags/                   # AGS service clients
│   ├── common/                # Shared utilities
│   ├── config/                # CloudSave configuration
│   ├── discord/               # Discord integration
│   ├── leaderboard/           # Leaderboard ranking fetch and Discord posting
│   ├── pb/                    # Generated protobuf code
│   ├── proto/                 # Protobuf definitions
│   ├── rolesync/              # Role synchronization
│   ├── service/               # gRPC service implementation
│   ├── storage/               # Storage abstraction
│   ├── taskscheduler/         # Scheduled task handler (routes by task name)
│   ├── tournament/            # Tournament API client and types
│   └── web/                   # Embedded web assets
├── web/                       # Admin panel frontend (React/Vite)
└── docs/                      # Documentation
```

## Adding New gRPC Endpoints

1. Define the RPC method in `pkg/proto/service.proto`:
   ```protobuf
   rpc MyMethod (MyRequest) returns (MyResponse) {
     option (google.api.http) = {
       post: "/v1/my-endpoint"
       body: "*"
     };
     option (permission.action) = CREATE;
     option (permission.resource) = "ADMIN:NAMESPACE:{namespace}:MYRESOURCE";
   }
   ```

2. Generate code:
   ```bash
   make proto
   ```

3. Implement the handler in `pkg/service/myService.go`

## Linting

Run golangci-lint:
```bash
golangci-lint run
```

All source files require the AccelByte copyright header.

## Testing via Swagger UI

1. Start the service:
   ```bash
   docker compose up --build
   ```

2. Open Swagger UI at `http://localhost:8000/discord/apidocs/`

3. For authenticated endpoints:
   - Click "Authorize"
   - Enter `Bearer <access_token>` in the value field
   - Use the demo Postman collection to obtain tokens

## Discord Development Tips

### Testing Webhooks Locally

Use a tunnel service like ngrok to expose your local server:
```bash
ngrok http 8000
```

Then configure your Discord application's Interactions Endpoint URL to the ngrok URL.

### Registering Slash Commands

Slash commands must be registered with Discord. Use the Discord Developer Portal or the Discord API directly. Commands are defined in the bot configuration and need to match the handlers in `pkg/discord/handler.go`.
