# Configuration

## Environment Variables

### AccelByte Configuration

| Variable | Required | Description |
|----------|----------|-------------|
| `AB_BASE_URL` | Yes | AGS environment URL (e.g., `https://demo.accelbyte.io`) |
| `AB_NAMESPACE` | Yes | Game namespace |
| `AB_CLIENT_ID` | Yes | OAuth client ID |
| `AB_CLIENT_SECRET` | Yes | OAuth client secret |

### Discord Configuration

| Variable | Required | Description |
|----------|----------|-------------|
| `DISCORD_PUBLIC_KEY` | Yes | Discord application public key for webhook verification |
| `DISCORD_GUILD_ID` | Yes | Discord server (guild) ID for role management |
| `DISCORD_BOT_TOKEN` | Yes | Discord bot token for API calls |
| `DISCORD_CLIENT_ID` | Yes | Discord OAuth client ID |
| `DISCORD_CLIENT_SECRET` | Yes | Discord OAuth client secret |
| `DISCORD_REDIRECT_URI` | Yes | OAuth callback URL (e.g., `https://your-domain/discord/link/callback`) |
| `DISCORD_STATE_SECRET` | Yes | Secret for signing OAuth state tokens and encrypting stored AGS refresh tokens |

### Application Settings

| Variable | Default | Description |
|----------|---------|-------------|
| `BASE_PATH` | `/discord` | URL base path for all endpoints |
| `PLUGIN_GRPC_SERVER_AUTH_ENABLED` | `true` | Enable/disable gRPC auth validation |
| `REGISTRATION_USERNAME_REQUIRED` | `false` | Require username during account registration |
| `TOURNAMENT_BASE_URL` | - | Base URL of the Tournament API service (enables `/tournament` commands) |

### Admin Panel Settings

| Variable | Default | Description |
|----------|---------|-------------|
| `STUDIO_ADMIN_ROLE_ID` | - | AGS role ID required to access admin panel (see note below) |
| `ADMIN_AUTH_DISABLED` | `false` | Bypass admin authentication (dev only) |

> **Finding STUDIO_ADMIN_ROLE_ID**: Log in to AGS Admin Portal → Open Developer Tools (F12) → Go to Application > Cookies → Copy `access_token` → Paste into [jwt.io](https://jwt.io) → Find the role ID in the `roles` array of the decoded payload.

## OAuth Client Permissions

### For AGS Private Cloud

| Resource | Permissions |
|----------|-------------|
| `ADMIN:NAMESPACE:{namespace}:USER` | Read |
| `ADMIN:NAMESPACE:{namespace}:USER:*` | Read, Update |
| `ADMIN:NAMESPACE:{namespace}:CLOUDSAVE:RECORD` | Create, Read, Update, Delete |
| `ADMIN:NAMESPACE:{namespace}:USER:*:STATITEM` | Create, Read, Update |
| `ADMIN:NAMESPACE:{namespace}:LEADERBOARD` | Read |
| `ADMIN:NAMESPACE:{namespace}:USER:*:LEADERBOARD` | Read |
| `ADMIN:NAMESPACE:{namespace}:STATITEM` | Read |
| `NAMESPACE:{namespace}:SESSION:GAME` | Create, Read, Update |
| `ADMIN:NAMESPACE:{namespace}:SESSION:PARTY` | Read |
| `ADMIN:NAMESPACE:{namespace}:GROUP` | Read |
| `ADMIN:NAMESPACE:{namespace}:GROUP:*:MEMBER` | Read |
| `ADMIN:NAMESPACE:{namespace}:GROUP:CONFIGURATION` | Read |

### For AGS Shared Cloud

| Permission | Read | Create | Update | Delete |
|------------|:----:|:------:|:------:|:------:|
| Cloud Save > Game Records | ✓ | ✓ | ✓ | ✓ |
| Cloud Save > Player Records | ✓ | ✓ | ✓ | ✓ |
| IAM > Users | ✓ | | ✓ | |
| Leaderboard > Leaderboard Configuration and Data | ✓ | | | |
| Leaderboard > User Visibility | ✓ | | ✓ | |
| Platform Store > Entitlement | ✓ | | ✓ | |
| Session > Game Session | ✓ | ✓ | ✓ | |
| Session > Party | ✓ | | | |
| Statistics > User's Statistics Value | ✓ | | | |
| Group > Group | ✓ | | | |
| Group > Group Member | ✓ | | | |
| Group > Group Configuration | ✓ | | | |

## CloudSave Configuration

Configuration is stored in CloudSave under the game record key `extend-discord-config`. This is managed through the admin panel.

### Game Record Structure

```json
{
  "version": 1,
  "updatedAt": "2024-01-01T00:00:00Z",
  "roleSync": {
    "mappings": [],
    "statisticsMappings": [],
    "discordRoles": {}
  },
  "rank": {
    "only_allow_me": false,
    "leaderboard_id": "",
    "statistic_keys": [],
    "bot_message": ""
  },
  "match": {
    "party_configuration_name": "",
    "versus_configuration_name": ""
  },
  "party": {
    "enabled": true,
    "session_template_name": "party-standard",
    "voice_channel_category": "Parties"
  },
  "leaderboardPost": {
    "leaderboard_id": "",
    "channel_id": "",
    "top_n": 10
  },
  "gameLaunch": {
    "enabled": false,
    "launch_commands": {}
  }
}
```

## Clan Sync Configuration

Clan sync state is stored in a separate CloudSave game record with key `extend-discord-clan-sync`.

### Clan Sync Record Structure

```json
{
  "max_synced_clans": 50,
  "requests": [
    {
      "ab_group_id": "group-uuid",
      "group_name": "My Clan",
      "requester_ab_user_id": "user-uuid",
      "requester_discord_id": "123456789",
      "status": "pending",
      "discord_role_id": "",
      "reject_reason": "",
      "requested_at": "2024-01-01T00:00:00Z",
      "decided_at": "",
      "decided_by": ""
    }
  ]
}
```

| Field | Description |
|-------|-------------|
| `max_synced_clans` | Maximum number of approved clan syncs (budget) |
| `requests[].ab_group_id` | AGS Group ID |
| `requests[].group_name` | Clan name at time of request |
| `requests[].requester_ab_user_id` | AGS user ID of the requesting clan leader |
| `requests[].requester_discord_id` | Discord user ID of the requesting clan leader |
| `requests[].status` | `pending`, `approved`, `rejected`, or `revoked` |
| `requests[].discord_role_id` | Discord role ID created on approval (cleared on revocation) |
| `requests[].reject_reason` | Optional reason provided by admin on rejection |
| `requests[].requested_at` | ISO 8601 timestamp of the request |
| `requests[].decided_at` | ISO 8601 timestamp of admin decision |
| `requests[].decided_by` | AGS user ID of the admin who approved/rejected/revoked |

## User Token Vault

User-scoped AGS refresh tokens are stored in CloudSave player records under key `extend-discord-user-token-v1`.

- Stored value is encrypted at rest using AES-GCM.
- Encryption key is derived from `DISCORD_STATE_SECRET` using HKDF.
- The provider exchanges refresh token -> access token when a user action needs a user-scoped AGS token.
- Tokens are rotated when AGS returns a new refresh token.

### Token Record Structure

```json
{
  "version": 1,
  "provider": "ags",
  "ciphertext": "<base64url>",
  "nonce": "<base64url>",
  "refreshExpiresAt": 1772423764,
  "updatedAt": "2026-02-20T00:00:00Z",
  "keyVersion": 1
}
```

### Role Sync Mappings

#### Entitlement-based Mappings

```json
{
  "mappings": [
    {
      "entitlement_sku": "premium-pass",
      "discord_role_id": "123456789",
      "discord_role_name": "Premium"
    }
  ]
}
```

#### Statistics-based Mappings

```json
{
  "statisticsMappings": [
    {
      "statistic_code": "player_level",
      "operator": ">=",
      "value": 50,
      "discord_role_id": "123456789",
      "discord_role_name": "Veteran"
    }
  ]
}
```

Supported operators: `==`, `!=`, `>`, `>=`, `<`, `<=`

### Rank Command Configuration

| Field | Description |
|-------|-------------|
| `only_allow_me` | Restrict `/rank user` subcommand |
| `leaderboard_id` | AGS leaderboard code |
| `statistic_keys` | List of statistic codes to display |
| `bot_message` | Message template with placeholders: `${user}`, `${rank}`, `${stat_key}` |

### Match Configuration

| Field | Description |
|-------|-------------|
| `party_configuration_name` | AGS session template for `/match` command |
| `versus_configuration_name` | AGS session template for `/versus` command |

### Party Configuration

| Field | Description |
|-------|-------------|
| `enabled` | Enable/disable `/party` commands (`create`, `join`, `leave`, `kick`, `invite`) |
| `session_template_name` | AGS session template for party creation |
| `voice_channel_category` | Discord category **ID or name** for created party voice channels |

### Game Launch Configuration

| Field | Description |
|-------|-------------|
| `enabled` | Enable/disable Launch Game buttons |
| `launch_commands` | Map of platform keys to launch URLs (e.g., `{"steam": "steam://run/480"}`) |
