# Admin Panel

The admin panel provides a web interface for configuring Discord integration features.

## Access

- **URL**: `/{BASE_PATH}/admin/` (e.g., `http://localhost:8000/discord/admin/`)
- **Authentication**: Requires AccelByte IAM login with the configured admin role

## Authentication

### Production

Users must authenticate via AccelByte IAM. The user's access token is validated and checked for the role specified in `STUDIO_ADMIN_ROLE_ID`.

To find your role ID:
1. Log in to AGS Admin Portal with an account that has the desired admin role
2. Open browser Developer Tools (F12)
3. Go to **Application** > **Cookies** and find the `access_token` cookie
4. Copy the access token value
5. Paste it into [jwt.io](https://jwt.io)
6. In the decoded payload, find the `roles` array and copy the role ID you want to use

### Local Development

For local development, set `ADMIN_AUTH_DISABLED=true` in your `.env` file to bypass authentication.

> **Warning**: Never enable `ADMIN_AUTH_DISABLED` in production environments.

## Pages

### Dashboard

Overview of the current configuration status.

### Role Mappings

Configure role synchronization based on entitlements and statistics. The page has three tabs:

#### Discord Roles Tab

Define friendly names for Discord role IDs. These names make it easier to reference roles in mappings.

![Discord Roles Configuration](./images/role-mapping-discord-roles.png)

#### Entitlements Tab

Configure entitlement-based role synchronization. When a user owns the specified entitlement, they receive the Discord role.

![Entitlement Role Mapping](./images/role-mapping-entitlement.png)

| Field | Description |
|-------|-------------|
| Entitlement SKU | The AGS entitlement SKU/item ID to match |
| Discord Roles | One or more Discord roles to assign |
| Enabled | Toggle to enable/disable this mapping |

#### Statistics Tab

Configure statistics-based role synchronization. When a user's statistic meets the condition, they receive the Discord role.

![Statistics Role Mapping](./images/role-mapping-statistics.png)

| Field | Description |
|-------|-------------|
| Statistic Code | The AGS statistic code to check |
| Operator | Comparison operator (`>=`, `>`, `==`, `!=`, `<`, `<=`) |
| Threshold | The value to compare against |
| Discord Roles | One or more Discord roles to assign |
| Enabled | Toggle to enable/disable this mapping |

### Rank Configuration

Configure the `/rank` command behavior with data source and message template.

![Rank Command Configuration](./images/rank.png)

#### Data Source

| Field | Description |
|-------|-------------|
| Leaderboard ID | AGS leaderboard code to query for rank |
| Statistic Keys | Comma-separated list of statistic codes to display |

#### Message Template

Build a custom response using placeholders. The preview shows how it will look.

| Placeholder | Value |
|-------------|-------|
| `${user}` | Discord mention of the target user |
| `${rank}` | Leaderboard rank or "Unranked" |
| `${<stat_key>}` | Value of the specified statistic |

Example: `${user} is on ranking #${rank}\nMMR: ${mmr}\nKDA: ${kill}/${death}/${assist}`

### Match Configuration

Configure session templates for the `/versus` and `/match` commands.

![Match Configuration](./images/versus-and-match.png)

| Field | Description |
|-------|-------------|
| Versus Session Configuration Name | AGS session template for `/versus` (1v1 matches) |
| Match Session Configuration Name | AGS session template for `/match` (multi-team matches) |

These must match session templates configured in AGS Session service.

### Party Configuration

Configure `/party` command behavior (`create`, `join`, `leave`, `kick`, `invite`).

| Field | Description |
|-------|-------------|
| Enable `/party` | Enable or disable party commands from Discord |
| Session Template Name | AGS session template used when creating a party |
| Voice Channel Category | Discord category **ID or name** where party voice channels are created |

All party fields are required when saving. Empty `Session Template Name` or `Voice Channel Category` is rejected by the admin API.

If the category value is a numeric Discord ID, the service resolves that ID directly and fails if it does not exist. If it is a name, the service uses an existing category with that name or creates it when missing.

During party invite acceptance, if Discord returns `40032` ("Target user is not connected to voice"), the user is still joined to the AGS party and receives a DM reminder to join voice manually.

### Leaderboard Post Configuration

Configure scheduled leaderboard posts to a Discord channel. This feature works with [AGS Extend Task Scheduler](https://docs.accelbyte.io) — create a scheduled task with **task name `leaderboardPost`** to trigger it.

![Leaderboard Post Configuration](./images/leaderboard-post.png)

| Field | Description |
|-------|-------------|
| Entry Format Template | Template for each entry using `{rank}`, `{mention}`, `{name}`, `{score}` |
| Header Text | Optional text above the leaderboard |
| Footer Text | Optional footer text |
| Use Code Block | Enable monospace formatting (legacy mode) |

The preview shows how the message will appear in Discord.

### Game Launch Configuration

Configure the Launch Game button shown in match notifications.

![Launch Game Button Configuration](./images/launch-game.png)

| Field | Description |
|-------|-------------|
| Enable Launch Game Button | Show/hide Launch Game buttons in notifications |
| Launch Commands | Map of platform keys to launch URLs |

Each key becomes a button labeled "Launch from \<Key\>". Example configurations:
- `steam` → `steam://run/480`
- `epic` → `com.epicgames.launcher://app/bytewars`

### Clan Discord Sync

Manage clan Discord sync requests submitted by clan leaders via `/clan request-discord-sync`.

| Field | Description |
|-------|-------------|
| Max Synced Clans | Budget limit for approved clan syncs (default: 50) |
| Budget Remaining | How many more clans can be approved |

The page shows requests grouped by status with tabs for **Pending**, **Approved**, **Rejected**, and **Revoked**.

#### Pending Requests

Each pending request shows the clan name, member count, join type, and requester. Actions:

| Action | Effect |
|--------|--------|
| **Approve** | Creates a Discord role "Clan · \<name\>" and assigns it to all linked clan members |
| **Reject** | Rejects the request with an optional reason |

#### Approved Requests

Approved clans show the linked Discord role. Actions:

| Action | Effect |
|--------|--------|
| **Revoke** | Deletes the Discord role from Discord (removing it from all members) and marks the request as revoked |

Rejected and revoked requests can be re-submitted by the clan leader.

#### Configuration Storage

Clan sync state is stored in a separate CloudSave game record with key `extend-discord-clan-sync`. See [Configuration](./configuration.md#clan-sync-configuration) for the record structure.

### Tournament Configuration

Configure tournament features in the admin panel. Tournament commands require the `TOURNAMENT_BASE_URL` environment variable to be set.

See [/tournament command documentation](./commands/tournament.md) for full details.

## Configuration Persistence

All configuration is stored in AGS CloudSave as a game record with key `extend-discord-config`. Changes are saved immediately and propagated to the running service.
