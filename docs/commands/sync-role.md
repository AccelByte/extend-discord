# /sync-role Command

Manually synchronizes Discord roles based on AccelByte Gaming Services data.

## Usage

```
/sync-role
```

No options required.

## How It Works

1. User runs `/sync-role` in Discord
2. Service looks up the AGS account linked to the Discord user
3. Service fetches the user's entitlements from AGS
4. Service fetches the user's statistics from AGS
5. Role mappings are evaluated against the user's data
6. Discord roles are added or removed as needed
7. User receives a summary of changes

## Role Mapping Types

### Entitlement-based Roles

Roles assigned when a user owns specific entitlements (items, passes, etc.).

![Entitlement Role Mapping](../images/role-mapping-entitlement.png)

Example: User owns "legendary-sword" entitlement → Assign "Whale" Discord role

### Statistics-based Roles

Roles assigned when a user's statistics meet certain thresholds.

![Statistics Role Mapping](../images/role-mapping-statistics.png)

Supported operators:
- `>=` (greater than or equal)
- `>` (greater than)
- `==` (equals)
- `!=` (not equals)
- `<` (less than)
- `<=` (less than or equal)

Example: User's `mmr >= 5000` → Assign "Above 5000" Discord role

### Discord Roles Registry

Define friendly names for Discord role IDs to make configuration easier.

![Discord Roles Configuration](../images/role-mapping-discord-roles.png)

## Response

The bot responds with an ephemeral message:

| Scenario | Response |
|----------|----------|
| Roles changed | "Roles synced. Added: X, Removed: Y." |
| No changes needed | "Your roles are already in sync." |
| Not linked | "Could not find a linked game account. Please link your account first." |
| Error | "Role sync failed. Please try again later." |

## Automatic Sync

Roles are automatically synced when:
- User completes the `/link` flow

For immediate sync after changes to entitlements or statistics, users should run `/sync-role`.

## Bot Permissions

The Discord bot requires:
- **Manage Roles** permission
- Bot role must be **higher** in the role hierarchy than roles it manages

## Errors

| Error | Cause |
|-------|-------|
| "Role sync is not configured" | Missing role sync service or IAM client |
| "Could not find a linked game account" | User's Discord ID not linked to an AGS account |
| "Role sync failed" | Error during sync (check logs) |

## Troubleshooting

### Roles not being assigned
1. Verify the bot has "Manage Roles" permission
2. Check the bot's role is higher than target roles in Discord settings
3. Verify role IDs in mappings are correct
4. Check entitlement SKUs match exactly

### Statistics not updating
1. Verify statistic codes match AGS configuration
2. Check operator and threshold values
3. Ensure user's statistics have been recorded in AGS
