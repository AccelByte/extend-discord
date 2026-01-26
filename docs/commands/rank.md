# /rank Command

Displays leaderboard ranking and statistics for a user.

## Usage

### Check your own rank
```
/rank me
```

### Check another user's rank
```
/rank user @username
```

## Subcommands

| Subcommand | Description |
|------------|-------------|
| `me` | Display your own ranking |
| `user` | Display another user's ranking (can be disabled) |

## How It Works

1. User runs `/rank me` or `/rank user @target`
2. Service resolves the Discord user to an AGS account
3. Service fetches leaderboard ranking (if configured)
4. Service fetches statistics (if configured)
5. Message is rendered using the configured template
6. User receives the formatted response

## Configuration

Configure the `/rank` command in the admin panel under **Rank Configuration**.

![Rank Command Configuration](../images/rank.png)

### Data Source

| Setting | Description |
|---------|-------------|
| Leaderboard ID | AGS leaderboard code to query for rank |
| Statistic Keys | Comma-separated list of statistic codes to display |

### Message Template

Build a custom response using placeholders. The admin panel shows a live preview.

| Placeholder | Value |
|-------------|-------|
| `${user}` | Discord mention of the target user |
| `${rank}` | Leaderboard rank number or "Unranked" |
| `${<stat_key>}` | Value of the specified statistic or "N/A" |

#### Example Template

```
${user} is on ranking #${rank}
MMR: ${mmr}
KDA: ${kill}/${death}/${assist}
Overall Rating: ${score}
```

## Response

The bot responds with an ephemeral message containing the rendered template.

If no template is configured, the default is:
> ${user} is ranked #${rank}

## Errors

| Error | Cause |
|-------|-------|
| "Ranking feature is not configured" | Service not initialized or no config |
| "Checking other users' rankings is disabled" | `only_allow_me` is enabled |
| "Your account is not linked" | User hasn't linked via `/link` |
| "That user's account is not linked" | Target user hasn't linked |
| "Failed to fetch ranking data" | Error querying AGS services |

## AGS Requirements

### Leaderboard Setup

1. Create a leaderboard in AGS Admin Portal
2. Use the leaderboard code as the Leaderboard ID
3. Ensure the leaderboard is active and has data

### Statistics Setup

1. Configure statistics in AGS Admin Portal
2. Use the exact statistic codes in Statistic Keys
3. Ensure game client is recording statistics
