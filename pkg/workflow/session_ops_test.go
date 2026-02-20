package workflow

import (
	"context"
	"errors"
	"testing"

	"extend-discord/pkg/ags"
	"extend-discord/pkg/usertoken"
)

type fakePartyReader struct {
	byUser map[string]*ags.UserPartyInfo
	err    error
}

func (f *fakePartyReader) GetUserPartyInfo(_ context.Context, userID string) (*ags.UserPartyInfo, error) {
	if f.err != nil {
		return nil, f.err
	}
	if info, ok := f.byUser[userID]; ok {
		return info, nil
	}
	return &ags.UserPartyInfo{UserID: userID}, nil
}

type fakePartyActions struct {
	joinPartyID  string
	joinToken    string
	leavePartyID string
	leaveToken   string
	kickPartyID  string
	kickTargetID string
	kickToken    string

	joinErr  error
	leaveErr error
	kickErr  error
}

func (f *fakePartyActions) JoinPartyAsUser(_ context.Context, partyID, accessToken string) error {
	f.joinPartyID = partyID
	f.joinToken = accessToken
	return f.joinErr
}

func (f *fakePartyActions) LeavePartyAsUser(_ context.Context, partyID, accessToken string) error {
	f.leavePartyID = partyID
	f.leaveToken = accessToken
	return f.leaveErr
}

func (f *fakePartyActions) KickPartyMemberAsUser(_ context.Context, partyID, targetUserID, accessToken string) error {
	f.kickPartyID = partyID
	f.kickTargetID = targetUserID
	f.kickToken = accessToken
	return f.kickErr
}

type fakeAccessTokenProvider struct {
	token string
	err   error
}

func (f *fakeAccessTokenProvider) GetAccessTokenForUser(_ context.Context, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

type fakeVoiceClient struct {
	err error
}

func (f *fakeVoiceClient) DisconnectUserFromVoice(_ context.Context, _, _ string) error {
	return f.err
}

func TestSessionOpsJoinUsersParty(t *testing.T) {
	t.Run("actor already in party", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor", PartyID: "party-1"},
					"target": {UserID: "target", PartyID: "party-2"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			nil,
		)

		err := ops.JoinUsersParty(context.Background(), "actor", "target")
		if !errors.Is(err, ErrActorAlreadyInParty) {
			t.Fatalf("JoinUsersParty() error = %v, want ErrActorAlreadyInParty", err)
		}
	})

	t.Run("target not in party", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor"},
					"target": {UserID: "target"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			nil,
		)

		err := ops.JoinUsersParty(context.Background(), "actor", "target")
		if !errors.Is(err, ErrTargetNotInParty) {
			t.Fatalf("JoinUsersParty() error = %v, want ErrTargetNotInParty", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		actions := &fakePartyActions{}
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor"},
					"target": {UserID: "target", PartyID: "party-2"},
				},
			},
			actions,
			&fakeAccessTokenProvider{token: "token-1"},
			nil,
		)

		err := ops.JoinUsersParty(context.Background(), "actor", "target")
		if err != nil {
			t.Fatalf("JoinUsersParty() error = %v", err)
		}
		if actions.joinPartyID != "party-2" {
			t.Fatalf("JoinUsersParty() joined party = %q, want %q", actions.joinPartyID, "party-2")
		}
	})

	t.Run("auth required propagated", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor"},
					"target": {UserID: "target", PartyID: "party-2"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{err: usertoken.ErrUserAuthRequired},
			nil,
		)

		err := ops.JoinUsersParty(context.Background(), "actor", "target")
		if !errors.Is(err, usertoken.ErrUserAuthRequired) {
			t.Fatalf("JoinUsersParty() error = %v, want ErrUserAuthRequired", err)
		}
	})
}

func TestSessionOpsLeaveOwnParty(t *testing.T) {
	t.Run("actor not in party", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor": {UserID: "actor"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			nil,
		)

		err := ops.LeaveOwnParty(context.Background(), "actor")
		if !errors.Is(err, ErrActorNotInParty) {
			t.Fatalf("LeaveOwnParty() error = %v, want ErrActorNotInParty", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		actions := &fakePartyActions{}
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor": {UserID: "actor", PartyID: "party-1"},
				},
			},
			actions,
			&fakeAccessTokenProvider{token: "token-1"},
			nil,
		)

		err := ops.LeaveOwnParty(context.Background(), "actor")
		if err != nil {
			t.Fatalf("LeaveOwnParty() error = %v", err)
		}
		if actions.leavePartyID != "party-1" {
			t.Fatalf("LeaveOwnParty() left party = %q, want %q", actions.leavePartyID, "party-1")
		}
	})
}

func TestSessionOpsKickFromOwnParty(t *testing.T) {
	t.Run("self kick blocked", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{byUser: map[string]*ags.UserPartyInfo{}},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			&fakeVoiceClient{},
		)

		_, err := ops.KickFromOwnParty(context.Background(), "actor", "actor", "guild-1", "discord-1")
		if !errors.Is(err, ErrSelfKickNotAllowed) {
			t.Fatalf("KickFromOwnParty() error = %v, want ErrSelfKickNotAllowed", err)
		}
	})

	t.Run("party mismatch", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor", PartyID: "party-1"},
					"target": {UserID: "target", PartyID: "party-2"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			&fakeVoiceClient{},
		)

		_, err := ops.KickFromOwnParty(context.Background(), "actor", "target", "guild-1", "discord-2")
		if !errors.Is(err, ErrPartyMismatch) {
			t.Fatalf("KickFromOwnParty() error = %v, want ErrPartyMismatch", err)
		}
	})

	t.Run("not leader", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor", PartyID: "party-1"},
					"target": {UserID: "target", PartyID: "party-1"},
				},
			},
			&fakePartyActions{kickErr: errors.New("publicPartyKickForbidden")},
			&fakeAccessTokenProvider{token: "token-1"},
			&fakeVoiceClient{},
		)

		_, err := ops.KickFromOwnParty(context.Background(), "actor", "target", "guild-1", "discord-2")
		if !errors.Is(err, ErrNotPartyLeader) {
			t.Fatalf("KickFromOwnParty() error = %v, want ErrNotPartyLeader", err)
		}
	})

	t.Run("voice disconnect warning", func(t *testing.T) {
		ops := NewSessionOps(
			&fakePartyReader{
				byUser: map[string]*ags.UserPartyInfo{
					"actor":  {UserID: "actor", PartyID: "party-1"},
					"target": {UserID: "target", PartyID: "party-1"},
				},
			},
			&fakePartyActions{},
			&fakeAccessTokenProvider{token: "token-1"},
			&fakeVoiceClient{err: errors.New("discord 40032")},
		)

		warning, err := ops.KickFromOwnParty(context.Background(), "actor", "target", "guild-1", "discord-2")
		if err != nil {
			t.Fatalf("KickFromOwnParty() error = %v", err)
		}
		if warning == "" {
			t.Fatal("KickFromOwnParty() warning is empty, want non-empty warning")
		}
	})
}
