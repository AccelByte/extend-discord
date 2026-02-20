package ags

import (
	"context"
	"strings"
	"testing"
)

func TestSessionClientJoinPartyAsUser_RequiresAccessToken(t *testing.T) {
	client := &SessionClient{}

	err := client.JoinPartyAsUser(context.Background(), "party-1", "")
	if err == nil {
		t.Fatal("JoinPartyAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access token is required") {
		t.Fatalf("JoinPartyAsUser() error = %v, want access token validation", err)
	}
}

func TestSessionClientLeavePartyAsUser_RequiresAccessToken(t *testing.T) {
	client := &SessionClient{}

	err := client.LeavePartyAsUser(context.Background(), "party-1", "")
	if err == nil {
		t.Fatal("LeavePartyAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access token is required") {
		t.Fatalf("LeavePartyAsUser() error = %v, want access token validation", err)
	}
}

func TestSessionClientKickPartyMemberAsUser_RequiresAccessToken(t *testing.T) {
	client := &SessionClient{}

	err := client.KickPartyMemberAsUser(context.Background(), "party-1", "target-1", "")
	if err == nil {
		t.Fatal("KickPartyMemberAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access token is required") {
		t.Fatalf("KickPartyMemberAsUser() error = %v, want access token validation", err)
	}
}

func TestSessionClientGetCurrentPartyAsUser_RequiresAccessToken(t *testing.T) {
	client := &SessionClient{}

	_, err := client.GetCurrentPartyAsUser(context.Background(), "")
	if err == nil {
		t.Fatal("GetCurrentPartyAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access token is required") {
		t.Fatalf("GetCurrentPartyAsUser() error = %v, want access token validation", err)
	}
}

func TestSessionClientEnsurePartyJoinCodeAsUser_RequiresAccessToken(t *testing.T) {
	client := &SessionClient{}

	_, err := client.EnsurePartyJoinCodeAsUser(context.Background(), "party-1", "")
	if err == nil {
		t.Fatal("EnsurePartyJoinCodeAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access token is required") {
		t.Fatalf("EnsurePartyJoinCodeAsUser() error = %v, want access token validation", err)
	}
}

func TestSessionClientEnsurePartyJoinCodeAsUser_RequiresPartyID(t *testing.T) {
	client := &SessionClient{}

	_, err := client.EnsurePartyJoinCodeAsUser(context.Background(), "", "token-1")
	if err == nil {
		t.Fatal("EnsurePartyJoinCodeAsUser() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "party ID is required") {
		t.Fatalf("EnsurePartyJoinCodeAsUser() error = %v, want party ID validation", err)
	}
}
