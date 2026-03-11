# /link Command

Links a Discord account to an AccelByte Gaming Services account.

## Usage

```
/link
```

No options required.

## How It Works

```mermaid
sequenceDiagram
    participant User
    participant Discord
    participant Service
    participant AGS

    User->>Discord: /link
    Discord->>Service: Interaction webhook
    Service->>Discord: OAuth button (ephemeral)
    User->>Service: Click "Link Account"
    Service->>User: Redirect to Discord OAuth
    User->>Discord: Authorize app
    Discord->>Service: OAuth callback with code
    Service->>User: Redirect to AGS login page
    User->>AGS: Login or Register
    AGS->>Service: Auth callback with token
    Service->>AGS: Create Discord platform link
    Service->>Service: Trigger role sync
    Service->>User: Success page
```

## Required Configuration

### Environment Variables

| Variable | Description |
|----------|-------------|
| `DISCORD_CLIENT_ID` | Discord OAuth application client ID |
| `DISCORD_CLIENT_SECRET` | Discord OAuth application client secret |
| `DISCORD_REDIRECT_URI` | Full callback URL (must match Discord app config) |
| `DISCORD_STATE_SECRET` | Secret for signing OAuth state tokens and encrypting stored AGS refresh tokens |

### Discord Application Setup

1. Go to [Discord Developer Portal](https://discord.com/developers/applications)
2. Select your application
3. Go to **OAuth2** > **General**
4. Add your redirect URI to **Redirects**:
   - Local: `http://localhost:8000/discord/link/callback`
   - Production (default `BASE_PATH=/discord`): `<Service URL>/discord/link/callback`
   - If `BASE_PATH` is customized, use `<Service URL><BASE_PATH>/link/callback`

> **Finding your Service URL**: In AGS Admin Portal, go to **Extend** > **Service Extension** > select your app. The **Service URL** is displayed on the app details page.

## Response

The bot responds with an ephemeral message (only visible to the user):

> Click the button below to link your Discord account to your game account:
>
> [Link Account]

## After Linking

Once linked, the service automatically:
1. Syncs Discord roles based on entitlement mappings
2. Syncs Discord roles based on statistics mappings
3. Stores encrypted AGS refresh token in CloudSave for user-scoped actions
4. Enables other commands that require a linked account

## Important Notes

### AGS Shared Cloud

> **Warning**: On AGS Shared Cloud environments, the `/link` command **only works when deployed to AGS**. Running locally will result in CORS errors during the OAuth callback because the AGS login page cannot redirect back to localhost.
>
> Other commands (`/sync-role`, `/rank`, `/versus`, `/match`, `/party create|join|leave|kick|invite`, `/tournament`) work locally.

### Local Development (Private Cloud)

For local development with AGS Private Cloud, you can test the full `/link` flow using ngrok or similar tunnel services.

## Errors

| Error | Cause |
|-------|-------|
| "Account linking is not configured" | Link handler not initialized (missing Discord config) |
| "Could not determine your Discord user ID" | Failed to extract user from interaction |

## Unlinking

Account unlinking is handled through the AGS Admin Portal under the user's profile, not through Discord commands.
