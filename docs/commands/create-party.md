# /party create Command

Creates an AGS party, creates a Discord voice channel, and sends DM invitations to selected users.

For party lifecycle commands (`/party join`, `/party leave`, `/party kick`, `/party invite`), see [`party-join-leave-kick.md`](./party-join-leave-kick.md).

## Usage

```text
/party create member1:@user1 [member2:@user2] ... [member10:@user10]
```

Legacy alias still accepted by backend: `/create-party`.

## Options

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `member1` | User | Yes | First invited user |
| `member2`-`member10` | User | No | Additional invited users |

## How It Works

1. Leader runs `/party create` and mentions users.
2. Service resolves all mentioned Discord users to linked AGS users.
3. Service creates an AGS party using configured `session_template_name`.
4. Service creates a Discord voice channel under configured `voice_channel_category`.
5. Service sends DM invitations with `Accept` / `Decline` buttons.
6. On `Accept`, service joins the user to party via user-scoped AGS token.

## User Token Behavior

- First `Accept` for a user may require OAuth consent (`Authorize and Join` button).
- After callback succeeds, service stores encrypted AGS refresh token in CloudSave.
- Next accepts reuse stored refresh token to mint access token silently (no consent prompt).

## Voice Channel Behavior

- `voice_channel_category` can be either category ID or category name.
- If ID is provided and not found, category creation is not attempted and the action fails for channel setup.
- If user is not connected to voice, Discord returns `40032`; party join still succeeds and the user gets a DM reminder to join voice manually.

## Required Configuration

Configure via admin panel at `/{BASE_PATH}/admin/` -> **Party Configuration**:

| Setting | Description |
|---------|-------------|
| `enabled` | Enables `/party create` command |
| `session_template_name` | AGS party session template |
| `voice_channel_category` | Discord category ID or name |

## Common Errors

| Error | Cause |
|-------|-------|
| "Party feature is not enabled..." | Party config is missing or disabled |
| "The following users need to link..." | One or more invited users are not linked |
| "Failed to authorize your account..." | Missing/invalid stored refresh token or token refresh failed |
| "Failed to join the party..." | Party expired, invalid code, or AGS join failure |
