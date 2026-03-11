# /party join, /party leave, /party kick, /party invite Commands

Party lifecycle commands for members and leaders.

## Usage

```text
/party join user:@someone
/party leave
/party kick user:@someone
/party invite user:@someone
```

## Command Rules

- `/party join user:@someone`
  - Joins the tagged user's current party.
  - Fails if you are already in another party (use `/party leave` first).
- `/party leave`
  - Leaves your current party.
- `/party kick user:@someone`
  - Leader-only operation.
  - Self-kick is blocked; use `/party leave` instead.
- `/party invite user:@someone`
  - Leader-only operation.
  - Invites the tagged user to your current party via DM Accept/Decline buttons.
  - Fails if the tagged user is already in a party.

## Token and Consent Behavior

- These commands use user-scoped AGS access tokens.
- If no valid refresh token is stored, the command returns an **Authorize** button to re-trigger OAuth consent.
- After successful consent, run the command again.

## Voice Behavior on Kick

- On successful `/party kick`, service attempts to disconnect the target user from voice.
- If disconnect fails (for example user is not currently connected), kick still succeeds and returns a warning.

## Invite Behavior

- `/party invite` requires inviter to be in a party and be the current party leader.
- If inviter has no stored valid refresh token, command returns an **Authorize** button; after consent, run command again.
- Invite DM reuses the same Accept/Decline flow as `/party create`.
- On accept, if Discord returns `40032` (not connected to voice), party join still succeeds and user gets a DM reminder to join voice manually.

## Common Errors

| Error | Cause |
|-------|-------|
| "You are already in a party. Use /party leave first." | Caller tried `/party join` while already in a party |
| "That user is not currently in a party." | Target for `/party join` or `/party kick` has no active party |
| "Only the party leader can kick members." | Non-leader tried `/party kick` |
| "You cannot kick yourself. Use /party leave." | Caller tried to kick themselves |
| "You are not currently in a party." | Caller tried `/party invite` without an active party |
| "Only the party leader can invite members." | Non-leader tried `/party invite` |
| "That user is already in a party." | Target for `/party invite` already has a party |
| "Authorization required..." | Missing/expired refresh token; consent required again |
