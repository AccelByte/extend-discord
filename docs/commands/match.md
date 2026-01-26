# /match Command

Creates a multi-player game session with specified users. Admin-only command.

## Usage

```
/match user1:@player1 user2:@player2 [user3:@player3] ... [user10:@player10]
```

## Options

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| user1 | User | Yes | First player |
| user2 | User | Yes | Second player |
| user3-user10 | User | No | Additional players |

Minimum 2 players required, maximum 10 players.

## Permission

This command has `DefaultMemberPermissions` set to restrict access. Only server administrators (or users with explicitly granted permissions) can use this command.

## How It Works

1. Admin runs `/match @player1 @player2 @player3 ...`
2. Service validates all users have linked accounts
3. Service queries AGS for each user's current party membership
4. Users are grouped into teams:
   - Users in the same party become a team
   - Solo users become individual teams
5. AGS game session is created with the team structure
6. Public message confirms match creation
7. All players receive DM with Launch Game button (if configured)

## Configuration

Configure the session template in the admin panel under **Match Configuration**.

![Match Command Configuration](../images/versus-and-match.png)

| Setting | Description |
|---------|-------------|
| Match Session Configuration Name | AGS session template for multi-team matches (e.g., `match-session`) |

Each user's party members are automatically included as a team.

### AGS Session Template

Create a session configuration in AGS Admin Portal:
- Type: Game Session
- Configure min/max players per team
- Configure min/max teams
- Set up team assignment rules

## Launch Game Button

If Game Launch is configured, all players receive DM messages with Launch Game buttons.

![Launch Game Button Configuration](../images/launch-game.png)

## Team Formation

Teams are formed based on existing AGS party membership:

### Solo Players
Players not in a party become a team of one.

### Party Members
If a specified player is in a party, their **entire party** joins as a team (including party members not explicitly mentioned in the command).

### Validation
- Two specified users cannot be in the same party (would create duplicate teams)
- All specified users must have linked accounts

## Example Scenarios

### All Solo Players
```
/match user1:@Alice user2:@Bob user3:@Charlie
```
Result: 3 teams of 1 player each

### Mixed Solo and Party
```
/match user1:@Alice user2:@Bob
```
Where Alice is in a party with Dave:
Result: Team 1 (Alice, Dave), Team 2 (Bob)

### Party vs Party
```
/match user1:@Alice user2:@Charlie
```
Where Alice is partied with Bob, Charlie is partied with Dave:
Result: Team 1 (Alice, Bob), Team 2 (Charlie, Dave)

## Response

### Success (Public)

> Match created with X teams! Players: @player1, @player2, @player3
> Open your game to join.

### Player DMs

Each player receives:
> A match has been created! Open your game to join.
>
> [Launch from Epic] [Launch from Steam]

## Errors

| Error | Cause |
|-------|-------|
| "Match command is not configured" | Missing service dependencies |
| "Match session configuration is not set up" | No party template configured |
| "Please specify at least 2 users" | Less than 2 users provided |
| "Duplicate users detected" | Same user specified twice |
| "User @name is not linked" | One or more users haven't used `/link` |
| "Users are in the same party..." | Two specified users share a party |
| "Failed to check party memberships" | AGS party query failed |
| "Failed to create match session" | AGS session creation failed |

## Bot Permissions

- Send Messages (in the command channel)
- Create DM channels
- Access to mention users

## Use Cases

### Tournament Organization
Admins can quickly create matches for tournament brackets.

### Custom Games
Create ad-hoc matches for community events.

### Testing
Set up test sessions with specific player configurations.
