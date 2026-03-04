package discord

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
	"time"
)

type recordingUserTokenProvider struct {
	calls chan string
	err   error
}

func (p *recordingUserTokenProvider) GetAccessTokenForUser(_ context.Context, userID string) (string, error) {
	select {
	case p.calls <- userID:
	default:
	}
	if p.err != nil {
		return "", p.err
	}
	return "access-token", nil
}

func TestHandleTournamentCreate_UsesAGSUserIDForTokenLookup(t *testing.T) {
	t.Parallel()

	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	tokenProvider := &recordingUserTokenProvider{
		calls: make(chan string, 1),
		err:   errors.New("stop after token lookup"),
	}
	handler.SetUserTokenProvider(tokenProvider)
	handler.partyUserResolver = func(_ context.Context, discordUserID string) (string, error) {
		if discordUserID == "discord-user-1" {
			return "ags-user-1", nil
		}
		return "", errors.New("not linked")
	}
	handler.SetTournamentService("http://localhost:8010/tournament")

	interaction := &Interaction{
		ApplicationID: "app-id",
		Token:         "interaction-token",
		Member: &Member{
			User: &User{ID: "discord-user-1"},
		},
		Data: &InteractionData{
			Options: []InteractionDataOption{
				{
					Name: "create",
					Type: discordOptionTypeSubcommand,
					Options: []InteractionDataOption{
						{Name: "name", Value: "Weekly Cup"},
						{Name: "max_participants", Value: float64(8)},
					},
				},
			},
		},
	}

	rr := httptest.NewRecorder()
	handler.handleTournamentCreate(context.Background(), rr, interaction)

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if response.Type != InteractionResponseTypeDeferredChannelMessage {
		t.Fatalf("response.Type = %d, want %d", response.Type, InteractionResponseTypeDeferredChannelMessage)
	}

	select {
	case got := <-tokenProvider.calls:
		if got != "ags-user-1" {
			t.Fatalf("GetAccessTokenForUser() called with userID = %q, want %q", got, "ags-user-1")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for token provider call")
	}
}
