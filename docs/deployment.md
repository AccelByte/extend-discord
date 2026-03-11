# Deployment

## Prerequisites

- [extend-helper-cli](https://github.com/AccelByte/extend-helper-cli) installed
- Access to AGS Admin Portal
- Docker installed and running

## Step 1: Create Extend Service Extension App

1. Log in to the AGS Admin Portal
2. Navigate to **Extend** > **Service Extension**
3. Click **Create New App**
4. Configure:
   - App Name: `discord-integration` (or your preferred name)
   - Note the generated **Namespace** and **App Name**

## Step 2: Configure OAuth Client Permissions

Ensure your OAuth client has the required permissions.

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

## Step 3: Configure Environment Variables

In the AGS Admin Portal, go to your app's **Environment Configuration** section.

### Required Secrets

| Secret | Value |
|--------|-------|
| `AB_CLIENT_ID` | Your OAuth client ID |
| `AB_CLIENT_SECRET` | Your OAuth client secret |
| `DISCORD_PUBLIC_KEY` | Discord app public key |
| `DISCORD_BOT_TOKEN` | Discord bot token |
| `DISCORD_CLIENT_SECRET` | Discord OAuth secret |
| `DISCORD_STATE_SECRET` | Random secret string (also used to encrypt stored AGS refresh tokens) |

### Required Variables

| Variable | Value |
|----------|-------|
| `AB_BASE_URL` | Your AGS environment URL |
| `AB_NAMESPACE` | Your game namespace |
| `DISCORD_GUILD_ID` | Your Discord server ID |
| `DISCORD_CLIENT_ID` | Discord OAuth client ID |
| `DISCORD_REDIRECT_URI` | `<Service URL><BASE_PATH>/link/callback` |
| `BASE_PATH` | `/discord` (or your preferred path) |
| `STUDIO_ADMIN_ROLE_ID` | AGS role ID for admin access (see below) |
| `TOURNAMENT_BASE_URL` | Base URL of the Tournament API service (optional, enables `/tournament` commands) |

### Finding STUDIO_ADMIN_ROLE_ID

1. Log in to AGS Admin Portal with an account that has the desired admin role
2. Open browser Developer Tools (F12)
3. Go to **Application** > **Cookies** and find the `access_token` cookie
4. Copy the access token value
5. Paste it into [jwt.io](https://jwt.io)
6. In the decoded payload, find the `roles` array and copy the role ID you want to use

### Finding Your Service URL

In AGS Admin Portal, go to **Extend** > **Service Extension** > select your app. The **Service URL** is displayed on the app details page. Use this URL for configuring Discord redirect URIs and interaction endpoints.

## Step 4: Build and Push Image

From your project directory, run:

```bash
extend-helper-cli image-upload --login --namespace <namespace> --app <app-name> --image-tag v1.0.0
```

Replace `<namespace>` and `<app-name>` with your values from Step 1.

## Step 5: Deploy Image

1. In the AGS Admin Portal, go to your app
2. Click **Image Version History**
3. Select the image you just pushed
4. Click **Deploy Image**
5. Wait for deployment to complete

## Step 6: Register Discord Slash Commands

Register your slash commands with the Discord API. You can use the Discord Developer Portal or make API calls directly.

### Required Commands

| Command | Type | Options |
|---------|------|---------|
| `/link` | CHAT_INPUT | None |
| `/sync-role` | CHAT_INPUT | None |
| `/rank` | CHAT_INPUT | Subcommands: `me`, `user` |
| `/versus` | CHAT_INPUT | Option: `opponent` (USER type) |
| `/match` | CHAT_INPUT | Options: `user1`-`user10` (USER type) |
| `/party` | CHAT_INPUT | Subcommands: `create`, `join`, `leave`, `kick`, `invite` |
| `/tournament` | CHAT_INPUT | Subcommands: `list`, `info`, `register`, `bracket`, `create`, `start`, `result` |

### Example: Register commands via curl

```bash
curl -X PUT \
  "https://discord.com/api/v10/applications/<APP_ID>/guilds/<GUILD_ID>/commands" \
  -H "Authorization: Bot <BOT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '[
    {"name": "link", "description": "Link your Discord account to your game account"},
    {"name": "sync-role", "description": "Sync your Discord roles with your game data"},
    {"name": "party", "description": "Party-related commands", "options": [
      {"name": "create", "description": "Create a party and invite other players", "type": 1},
      {"name": "join", "description": "Join a user's current party", "type": 1},
      {"name": "leave", "description": "Leave your current party", "type": 1},
      {"name": "kick", "description": "Kick a user from your party (Leader only)", "type": 1},
      {"name": "invite", "description": "Invite a user to your current party (Leader only)", "type": 1}
    ]},
    {"name": "tournament", "description": "Tournament commands", "options": [
      {"name": "list", "description": "List available tournaments", "type": 1},
      {"name": "info", "description": "View tournament details", "type": 1, "options": [
        {"name": "tournament_id", "description": "Tournament ID", "type": 3, "required": true}
      ]},
      {"name": "register", "description": "Register for a tournament", "type": 1, "options": [
        {"name": "tournament_id", "description": "Tournament ID to register for", "type": 3, "required": true}
      ]},
      {"name": "bracket", "description": "View tournament bracket and matchups", "type": 1, "options": [
        {"name": "tournament_id", "description": "Tournament ID", "type": 3, "required": true}
      ]},
      {"name": "create", "description": "Create a new tournament (Admin only)", "type": 1, "options": [
        {"name": "name", "description": "Tournament name", "type": 3, "required": true},
        {"name": "max_participants", "description": "Maximum number of participants", "type": 4, "required": true},
        {"name": "description", "description": "Tournament description", "type": 3}
      ]},
      {"name": "start", "description": "Manage tournament lifecycle (Admin only)", "type": 1, "options": [
        {"name": "tournament_id", "description": "Tournament ID", "type": 3, "required": true},
        {"name": "action", "description": "Action: activate, begin, or cancel", "type": 3, "required": true}
      ]},
      {"name": "result", "description": "Submit a match result (Admin only)", "type": 1, "options": [
        {"name": "tournament_id", "description": "Tournament ID", "type": 3, "required": true},
        {"name": "match_id", "description": "Match ID", "type": 3, "required": true},
        {"name": "winner", "description": "The winning user", "type": 6, "required": true}
      ]}
    ]},
    ...
  ]'
```

## Step 7: Configure Discord Interactions Endpoint

1. Go to the [Discord Developer Portal](https://discord.com/developers/applications)
2. Select your application
3. Go to **General Information**
4. Set **Interactions Endpoint URL** to:
   ```
   <Service URL><BASE_PATH>/interactions
   ```
5. Discord will verify the endpoint before saving

## Step 8: Update Discord OAuth Redirect URI

1. In Discord Developer Portal, go to **OAuth2** > **General**
2. Update **Redirects** to include your production URL:
   ```
   <Service URL><BASE_PATH>/link/callback
   ```
3. Update `DISCORD_REDIRECT_URI` in AGS to match exactly

## Step 9: Configure Role Mappings

1. Access the admin panel at `<Service URL><BASE_PATH>/admin/`
2. Log in with an account that has the `STUDIO_ADMIN_ROLE_ID` role
3. Configure:
   - Role mappings (entitlement and statistics based)
   - Rank command settings
   - Match session templates
   - Party configuration (`/party create`, `/party join`, `/party leave`, `/party kick`, `/party invite`)
4. If using tournaments, set `TOURNAMENT_BASE_URL` in environment variables

## Verification

1. Test `/link` command in Discord
2. Complete the OAuth flow
3. Verify account linking in AGS
4. Test `/sync-role` to verify role assignment
5. Test `/party` flows (`create`, `join`, `leave`, `kick`, `invite`) including consent re-trigger when refresh token is missing
6. Test `/tournament` commands (if `TOURNAMENT_BASE_URL` is configured): `list`, `register`, `bracket`
7. Check admin panel access

## Troubleshooting

### Interactions endpoint verification fails
- Ensure `DISCORD_PUBLIC_KEY` is correctly set
- Check the service is accessible from the internet
- Verify the URL path is correct

### OAuth callback fails / CORS errors
- Verify `DISCORD_REDIRECT_URI` matches exactly what's configured in Discord Developer Portal
- For AGS Shared Cloud, the `/link` command only works when deployed (not localhost)
- Check `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET` are correct

### Command shows "Unknown command"
- Re-register slash commands after deployment, including `/party create|join|leave|kick|invite`
- Verify command is registered to the same guild (`DISCORD_GUILD_ID`) where you test it
- If using global commands, wait for Discord propagation before testing

### Roles not syncing
- Ensure the bot has the "Manage Roles" permission
- Verify the bot's role is higher than the roles it's trying to assign
- Check role mappings in the admin panel
