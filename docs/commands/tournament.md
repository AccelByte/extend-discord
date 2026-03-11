# /tournament Command

Manages tournaments — listing, registering, viewing brackets, and admin lifecycle operations.

## Usage

### Player Commands

```
/tournament list
/tournament info tournament_id:<id>
/tournament register tournament_id:<id>
/tournament bracket tournament_id:<id>
```

### Admin Commands

```
/tournament create name:<name> max_participants:<number> [description:<text>]
/tournament start tournament_id:<id> action:<activate|begin|cancel>
/tournament result tournament_id:<id> match_id:<id> winner:@user
```

## Subcommands

| Subcommand | Description | Who |
|------------|-------------|-----|
| `list` | List available tournaments (paginated, up to 10) | Any linked user |
| `info` | View tournament details (name, description, status, player count) | Any linked user |
| `register` | Register for a tournament | Any linked user |
| `bracket` | View tournament bracket grouped by round | Any linked user |
| `create` | Create a new tournament | Admin |
| `start` | Manage tournament lifecycle (activate / begin / cancel) | Admin |
| `result` | Submit a match result by selecting the winner | Admin |

## How It Works

All tournament commands require a linked account (`/link`). The service uses a user-scoped AGS token to authenticate against the external Tournament API.

```mermaid
sequenceDiagram
    participant User
    participant Discord
    participant Service
    participant TournamentAPI

    User->>Discord: /tournament <subcommand>
    Discord->>Service: Interaction webhook
    Service->>Service: Defer ephemeral response
    Service->>Service: Get user access token (via stored refresh token)
    Service->>TournamentAPI: API call with user token
    TournamentAPI->>Service: Response
    Service->>Discord: Edit deferred response
```

## Subcommand Details

### /tournament list

Lists up to 10 tournaments with name, status, player count, and ID.

**Response:**
> **Tournaments** (3 total)
>
> **Summer Cup** — Registration Open (5/16 players)
> ID: `abc123`

### /tournament info

Shows detailed information about a single tournament.

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `tournament_id` | String | Yes | Tournament ID |

**Response:**
> **Summer Cup**
> A casual summer tournament
>
> **Status:** Registration Open
> **Players:** 5 / 16
> **ID:** `abc123`

### /tournament register

Registers the caller for a tournament.

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `tournament_id` | String | Yes | Tournament ID to register for |

Player name display uses a fallback chain:
1. `DisplayName` from the Tournament API response
2. `Username` from the Tournament API response
3. Discord display name (`GlobalName` or `Username`)

**Response:**
> Successfully registered for the tournament!
> Player: **PlayerName**
> Tournament ID: `abc123`

### /tournament bracket

Displays the tournament bracket grouped by round. The final round is labeled "Final".

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `tournament_id` | String | Yes | Tournament ID |

**Response:**
> **Tournament Bracket**
> ID: `abc123`
>
> **— Round 1 —**
> `a1b2c3d4` Alice vs Bob — Pending
> `e5f6g7h8` Charlie vs Dave — Winner: **Charlie**
>
> **— Final —**
> `i9j0k1l2` TBD vs Charlie — Pending

Match IDs are truncated to 8 characters for readability.

### /tournament create (Admin)

Creates a new tournament.

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `name` | String | Yes | Tournament name |
| `max_participants` | Integer | Yes | Maximum participants (minimum 2) |
| `description` | String | No | Tournament description |

**Response:**
> Tournament created!
> **Summer Cup**
> ID: `abc123`
> Max Players: 16
>
> Use `/tournament start abc123` to open registration and start.

### /tournament start (Admin)

Manages tournament lifecycle transitions.

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `tournament_id` | String | Yes | Tournament ID |
| `action` | String | Yes | One of: `activate`, `begin`, `cancel` |

**Actions:**

| Action | Effect |
|--------|--------|
| `activate` | Opens registration — players can use `/tournament register` |
| `begin` | Generates brackets and starts the tournament |
| `cancel` | Cancels the tournament |

### /tournament result (Admin)

Submits a match result by specifying the winner.

**Options:**

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `tournament_id` | String | Yes | Tournament ID |
| `match_id` | String | Yes | Match ID (from `/tournament bracket`) |
| `winner` | User | Yes | The winning user (Discord mention) |

The winner's Discord ID is resolved to an AGS user ID via platform linking. The winner must have a linked account.

**Response:**
> Match result submitted! Winner: @Alice
> Match: `a1b2c3d4`

## Required Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TOURNAMENT_BASE_URL` | Yes | Base URL of the Tournament API service |

If `TOURNAMENT_BASE_URL` is not set, all `/tournament` subcommands respond with "Tournament feature is not configured."

### Account Linking

All tournament commands require the user to have linked their Discord account via `/link`. The service uses the stored AGS refresh token to obtain a user-scoped access token for Tournament API calls.

## Errors

| Error | Cause |
|-------|-------|
| "Tournament feature is not configured." | `TOURNAMENT_BASE_URL` not set |
| "Your account is not linked. Use /link first." | User has no linked AGS account or stored token |
| "User authentication is not configured." | User token provider not initialized |
| "You are already registered for this tournament." | Duplicate registration (409) |
| "Tournament or match not found." | Invalid tournament or match ID (404) |
| "Invalid request." | Bad input (400) |
| "You don't have permission for this action." | Insufficient permissions (403) |
| "Could not resolve @user to a game account." | Winner in `/tournament result` is not linked |

## Tournament Lifecycle

```
Created → (activate) → Registration Open → (begin) → In Progress → Completed
                ↘                    ↘
              (cancel)            (cancel)
                ↓                    ↓
            Cancelled            Cancelled
```

1. **Create** the tournament with `/tournament create`
2. **Activate** registration with `/tournament start <id> action:activate`
3. Players **register** with `/tournament register <id>`
4. **Begin** the tournament with `/tournament start <id> action:begin` (generates brackets)
5. View brackets with `/tournament bracket <id>`
6. Submit results with `/tournament result <id> match_id:<mid> winner:@user`
7. Optionally **cancel** at any point with `/tournament start <id> action:cancel`
