# /clan Command

Clan-related commands for Discord integration with AGS Groups.

## Usage

```
/clan request-discord-sync
```

## Subcommands

| Subcommand | Description | Who |
|------------|-------------|-----|
| `request-discord-sync` | Request Discord role sync for your clan | Clan leader only |

## How It Works

```mermaid
sequenceDiagram
    participant Leader
    participant Discord
    participant Service
    participant AGS
    participant Admin

    Leader->>Discord: /clan request-discord-sync
    Discord->>Service: Interaction webhook
    Service->>Discord: Deferred ephemeral response
    Service->>Service: Get user access token (stored refresh token)
    Service->>AGS: Get user's group info
    Service->>AGS: Get group details
    Service->>Service: Verify user is clan leader
    Service->>AGS: Save pending request (CloudSave)
    Service->>Discord: Edit response: "Sync requested, admin will review"

    Note over Admin: Admin reviews in Admin Panel

    alt Approve
        Admin->>Service: Approve request
        Service->>Discord: Create "Clan - [name]" role
        Service->>AGS: List clan members
        Service->>Discord: Assign role to all linked members
    else Reject
        Admin->>Service: Reject request (optional reason)
    else Revoke (previously approved)
        Admin->>Service: Revoke sync
        Service->>Discord: Delete clan role
    end
```

### /clan request-discord-sync

Submits a request to sync your clan with a dedicated Discord role. Only the clan leader can submit this request. An admin must approve it via the [Admin Panel](../admin-panel.md#clan-discord-sync).

**What happens on approval:**
1. A Discord role named "Clan · \<clan name\>" is created
2. The role is assigned to all clan members who have linked their Discord accounts via `/link`

**What happens on revocation:**
1. The Discord role is deleted (automatically removing it from all members)

**Response:**
> Discord sync requested for **My Clan**. An admin will review your request.

## Request Statuses

| Status | Description |
|--------|-------------|
| `pending` | Request submitted, awaiting admin review |
| `approved` | Admin approved — Discord role created and assigned |
| `rejected` | Admin rejected — optional reason provided |
| `revoked` | Previously approved sync revoked — Discord role deleted |

A rejected or revoked request can be re-submitted by the clan leader, which resets it to `pending`.

## Required Configuration

### Account Linking

The clan leader must have linked their Discord account via `/link`. The service uses the stored AGS refresh token to obtain a user-scoped access token for Group API calls.

### AGS Group Setup

The clan must exist as an AGS Group with a configured admin role. The service checks the group's configuration code to determine the admin role ID and verifies the requesting user holds that role.

### OAuth Client Permissions

In addition to the base permissions, clan features require:

**Private Cloud:**

| Resource | Permissions |
|----------|-------------|
| `ADMIN:NAMESPACE:{namespace}:GROUP` | Read |
| `ADMIN:NAMESPACE:{namespace}:GROUP:*:MEMBER` | Read |
| `ADMIN:NAMESPACE:{namespace}:GROUP:CONFIGURATION` | Read |

**Shared Cloud:**

| Permission | Read |
|------------|:----:|
| Group > Group | Yes |
| Group > Group Member | Yes |
| Group > Group Configuration | Yes |

## Errors

| Error | Cause |
|-------|-------|
| "You must link your account first. Use `/link` to get started." | User has no linked AGS account |
| "Failed to get your account credentials. Please re-link with `/link`." | Stored refresh token expired or invalid |
| "Clan features are not configured." | Group client or user token provider not initialized |
| "You are not in a clan. Join or create a clan first." | User is not a member of any AGS Group |
| "Only clan leaders can request Discord sync." | User does not hold the admin role in their clan |
| "Your clan **X** already has a pending sync request." | A pending request already exists for this clan |
| "Your clan **X** already has a approved sync request." | The clan is already synced |
| "Failed to submit sync request. Please try again." | CloudSave write failed |

## Admin Panel

Admins manage clan sync requests in the [Clan Discord Sync](../admin-panel.md#clan-discord-sync) page of the admin panel. See the admin panel documentation for details on approving, rejecting, and revoking requests.
