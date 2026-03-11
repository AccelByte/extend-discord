# Architecture

## Request Flow

```mermaid
flowchart LR
    Client[HTTP Client] --> Gateway[gRPC Gateway :8000]
    Gateway --> Server[gRPC Server :6565]
    Server --> Service[Service Implementation]
```

Discord interactions follow a direct HTTP handler path:

```mermaid
flowchart LR
    Discord[Discord Webhook] --> Handler[HTTP Handler :8000]
    Handler --> Discord_Handler[Discord Handler]
    Discord_Handler --> AGS[AGS Services]
```

## Component Overview

### Core Components

| Component | Path | Description |
|-----------|------|-------------|
| Discord Handler | `pkg/discord/` | Handles Discord interactions, slash commands, and OAuth |
| Admin Handler | `pkg/admin/` | Admin panel API and authentication |
| Role Sync | `pkg/rolesync/` | Synchronizes Discord roles with AGS data |
| User Token Vault | `pkg/usertoken/` | Stores encrypted AGS refresh tokens and refreshes user-scoped access tokens |
| Task Scheduler | `pkg/taskscheduler/` | Handles scheduled tasks from AGS Extend Task Scheduler (routes by task name) |
| Leaderboard | `pkg/leaderboard/` | Posts leaderboard rankings to Discord channels |
| Config Manager | `pkg/config/` | CloudSave-based configuration management |
| Tournament | `pkg/tournament/` | Tournament API client (list, register, bracket, admin lifecycle) |
| AGS Clients | `pkg/ags/` | AccelByte service clients (IAM, Sessions, Statistics, etc.) |

### Key Files

| File | Purpose |
|------|---------|
| `main.go` | Application entry point, server initialization |
| `pkg/discord/handler.go` | Discord interaction webhook handler |
| `pkg/discord/link_*.go` | Account linking OAuth flow |
| `pkg/admin/handler.go` | Admin API endpoints |
| `pkg/rolesync/service.go` | Role synchronization logic |
| `pkg/taskscheduler/handler.go` | Scheduled task routing and execution |
| `pkg/leaderboard/service.go` | Leaderboard fetching and Discord posting |
| `pkg/config/manager.go` | CloudSave configuration refresh |
| `pkg/tournament/client.go` | Tournament API client and types |

## Port Configuration

| Port | Protocol | Service |
|------|----------|---------|
| 6565 | gRPC | Core gRPC server |
| 8000 | HTTP | gRPC-Gateway, Discord webhooks, Admin panel |
| 8080 | HTTP | Prometheus metrics at `/metrics` |

## Data Flow

### Account Linking

```mermaid
sequenceDiagram
    participant User
    participant Discord
    participant Service
    participant AGS

    User->>Discord: /link
    Discord->>Service: Interaction webhook
    Service->>Discord: OAuth button (ephemeral)
    User->>Service: Click OAuth button
    Service->>User: Redirect to Discord OAuth
    User->>Discord: Authorize
    Discord->>Service: OAuth callback
    Service->>User: Redirect to AGS login
    User->>AGS: Login/Register
    AGS->>Service: Auth callback
    Service->>AGS: Create platform link
    Service->>Service: Sync roles
    Service->>User: Success page
```

### Role Synchronization

```mermaid
sequenceDiagram
    participant User
    participant Discord
    participant Service
    participant AGS

    User->>Discord: /sync-role
    Discord->>Service: Interaction webhook
    Service->>AGS: Get user entitlements
    Service->>AGS: Get user statistics
    Service->>Service: Evaluate role mappings
    Service->>Discord: Add/remove roles
    Service->>Discord: Response (ephemeral)
```

### Match Creation

```mermaid
sequenceDiagram
    participant Admin
    participant Discord
    participant Service
    participant AGS

    Admin->>Discord: /match @p1 @p2 @p3
    Discord->>Service: Interaction webhook
    Service->>AGS: Resolve Discord IDs to AGS users
    Service->>AGS: Query party memberships
    Service->>Service: Build teams from parties
    Service->>AGS: Create game session
    Service->>Discord: Public confirmation
    Service->>Discord: DM players with launch button
```

### Party Invite Accept (User Token Flow)

```mermaid
sequenceDiagram
    participant Invitee
    participant Discord
    participant Service
    participant CloudSave
    participant AGS

    Invitee->>Discord: Click "Accept" in DM
    Discord->>Service: Component interaction
    Service->>CloudSave: Load encrypted AGS refresh token

    alt Refresh token exists and valid
        Service->>AGS: Refresh token grant
        AGS->>Service: User access token
    else Missing/invalid refresh token
        Service->>Discord: "Authorize and Join" link button
        Invitee->>Discord: Authorize
        Discord->>Service: OAuth callback
        Service->>CloudSave: Save encrypted refresh token
    end

    Service->>AGS: Join party by code as user
    Service->>Discord: Update invite message + voice handling
```

### Tournament

```mermaid
sequenceDiagram
    participant User
    participant Discord
    participant Service
    participant CloudSave
    participant TournamentAPI

    User->>Discord: /tournament <subcommand>
    Discord->>Service: Interaction webhook
    Service->>Discord: Deferred ephemeral response
    Service->>CloudSave: Load encrypted AGS refresh token
    CloudSave->>Service: Refresh token
    Service->>Service: Exchange refresh token for access token
    Service->>TournamentAPI: API call with user token
    TournamentAPI->>Service: Response
    Service->>Discord: Edit deferred response with result
```

### Clan Discord Sync

```mermaid
sequenceDiagram
    participant Leader
    participant Discord
    participant Service
    participant CloudSave
    participant AGS Groups

    Leader->>Discord: /clan request-discord-sync
    Discord->>Service: Interaction webhook
    Service->>Discord: Deferred ephemeral response
    Service->>CloudSave: Get user refresh token
    Service->>AGS Groups: Get user's group info (user token)
    Service->>AGS Groups: Get group details + verify leader role
    Service->>CloudSave: Save pending request (clan-sync record)
    Service->>Discord: "Sync requested, admin will review"

    Note over Service: Admin approves via Admin Panel

    Service->>Discord: Create "Clan · [name]" role
    Service->>AGS Groups: List clan member user IDs
    loop Each linked member
        Service->>Discord: Assign clan role
    end
```

### Task Scheduler (Scheduled Leaderboard Post)

The service integrates with [AGS Extend Task Scheduler](https://docs.accelbyte.io) via a sidecar pattern. The Extend platform runs a sidecar container alongside the app that calls the `RunScheduledTask` gRPC method when a task is triggered.

```mermaid
sequenceDiagram
    participant Scheduler as AGS Task Scheduler
    participant Sidecar as Extend Sidecar
    participant Service as App Container (gRPC :6565)
    participant AGS as AGS Services
    participant Discord

    Scheduler->>Sidecar: Trigger scheduled task
    Sidecar->>Service: RunScheduledTask(task_name, run_id, ...)
    Service->>Service: Route by task_name

    alt task_name = "leaderboardPost"
        Service->>AGS: Get leaderboard rankings
        Service->>AGS: Resolve user display names (IAM)
        Service->>AGS: Resolve Discord IDs (optional)
        Service->>Discord: Post embed to channel
        Service->>Sidecar: Success response
    else unknown task
        Service->>Sidecar: Error: unknown task name (400)
    end
```

#### Task Routing

The handler in `pkg/taskscheduler/handler.go` routes tasks by `task_name`:

| Task Name | Handler | Description |
|-----------|---------|-------------|
| `leaderboardPost` | `leaderboard.Service.PostLeaderboardUpdate` | Fetches top N rankings and posts a formatted embed to a Discord channel |

The `task_name` must match what is configured in the AGS Task Scheduler dashboard. Unknown task names return a 400 error.
