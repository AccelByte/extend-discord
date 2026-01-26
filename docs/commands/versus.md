# /versus Command

Challenges another user to a 1v1 match.

## Usage

```
/versus @opponent
```

## Options

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| opponent | User | Yes | The user to challenge |

## How It Works

```mermaid
sequenceDiagram
    participant Challenger
    participant Discord
    participant Service
    participant Opponent
    participant AGS

    Challenger->>Discord: /versus @opponent
    Discord->>Service: Interaction webhook
    Service->>AGS: Validate both users linked
    Service->>Discord: Public message in channel
    Service->>Opponent: DM with Accept/Decline

    alt Accept
        Opponent->>Service: Click Accept
        Service->>AGS: Create game session
        Service->>Discord: Post acceptance to channel
        Service->>Challenger: DM with Launch Game
        Service->>Opponent: Update DM with Launch Game
    else Decline
        Opponent->>Service: Click Decline
        Service->>Discord: Post decline to channel
        Service->>Challenger: DM notification
    end
```

## Configuration

Configure the session template in the admin panel under **Match Configuration**.

![Versus Command Configuration](../images/versus-and-match.png)

| Setting | Description |
|---------|-------------|
| Versus Session Configuration Name | AGS session template for 1v1 matches (e.g., `versus-1v1`) |

### AGS Session Template

Create a session configuration in AGS Admin Portal:
- Type: Game Session
- Min/Max players: 2
- Configure matchmaking rules as needed

## Launch Game Button

If Game Launch is configured, both players receive DM messages with Launch Game buttons after accepting.

![Launch Game Button Configuration](../images/launch-game.png)

## Response

### Initial Response (Public)

> @challenger challenged @opponent to a 1v1 match!

### Opponent DM

> @challenger challenged you to a 1v1 match!
>
> [Accept] [Decline]

### After Accept (Public)

> @opponent accepted the 1v1 challenge from @challenger! Match created — open your game to join.

### After Decline (Public)

> @opponent declined the 1v1 challenge from @challenger.

## Errors

| Error | Cause |
|-------|-------|
| "1v1 challenges are not configured" | Missing session client or config |
| "Versus session configuration is not set up" | No versus template configured |
| "Please mention a user to challenge" | No opponent specified |
| "You cannot challenge yourself!" | Tried to challenge self |
| "Your account is not linked" | Challenger hasn't used `/link` |
| "Your opponent's account is not linked" | Opponent hasn't used `/link` |
| "Failed to create the match session" | AGS session creation failed |

## Button Expiration

The Accept/Decline buttons in the DM remain active until clicked. After clicking:
- Buttons are disabled (greyed out)
- Message is updated to show the result (Accepted/Declined)

## Requirements

### Both Users Must Be Linked

Both the challenger and opponent must have linked their Discord accounts via `/link` before a versus match can be created.

### Bot Permissions

- Send Messages (in the challenge channel)
- Create DM channels
- Access to the guild for user mentions
