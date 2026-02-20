package discord

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func TestLinkHandlerVerifyStateV2WithAction(t *testing.T) {
	h := NewLinkHandler(&LinkConfig{StateSecret: "test-secret"}, nil, testLogger())

	state := h.generateState("discord-user-1", &OAuthActionState{
		Type:     OAuthActionTypePartyAccept,
		PartyID:  "party-1",
		JoinCode: "join-123",
	})

	verified, err := h.verifyState(state)
	if err != nil {
		t.Fatalf("verifyState() error = %v", err)
	}
	if verified.DiscordUserID != "discord-user-1" {
		t.Fatalf("verifyState() discord user = %q, want %q", verified.DiscordUserID, "discord-user-1")
	}
	if verified.Action == nil || verified.Action.Type != OAuthActionTypePartyAccept {
		t.Fatalf("verifyState() action = %+v, want party_accept", verified.Action)
	}
	if verified.Action.JoinCode != "join-123" {
		t.Fatalf("verifyState() join code = %q, want %q", verified.Action.JoinCode, "join-123")
	}
}

func TestLinkHandlerVerifyStateSupportsLegacyFormat(t *testing.T) {
	h := NewLinkHandler(&LinkConfig{StateSecret: "test-secret"}, nil, testLogger())

	timestamp := time.Now().Unix()
	data := fmt.Sprintf("%s:%d", "discord-user-legacy", timestamp)
	signature := h.signState(data)
	legacyState := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", data, signature)))

	verified, err := h.verifyState(legacyState)
	if err != nil {
		t.Fatalf("verifyState() error = %v", err)
	}
	if verified.DiscordUserID != "discord-user-legacy" {
		t.Fatalf("verifyState() discord user = %q, want %q", verified.DiscordUserID, "discord-user-legacy")
	}
	if verified.Action != nil {
		t.Fatalf("verifyState() action = %+v, want nil", verified.Action)
	}
}

func TestLinkHandlerVerifyStateRejectsInvalidActionPayload(t *testing.T) {
	h := NewLinkHandler(&LinkConfig{StateSecret: "test-secret"}, nil, testLogger())

	state := h.generateState("discord-user-1", &OAuthActionState{
		Type: OAuthActionTypePartyAccept,
	})

	if _, err := h.verifyState(state); err == nil {
		t.Fatal("verifyState() expected error for invalid action payload, got nil")
	}
}

func TestLinkHandlerGenerateOAuthActionURL_CompactStateLength(t *testing.T) {
	h := NewLinkHandler(&LinkConfig{
		ClientID:    "1234567890123456789",
		RedirectURI: "https://example-very-long-domain-name-for-testing.accelbyte.net/discord/link/callback",
		StateSecret: "test-secret",
	}, nil, testLogger())

	url := h.GenerateOAuthActionURL("1234567890123456789", &OAuthActionState{
		Type:           OAuthActionTypePartyAccept,
		PartyID:        "9fa846a52bad48bdbfed3928ac9a040e",
		JoinCode:       "J0AE",
		GuildID:        "1463769958965317890",
		VoiceChannelID: "1474266495319019561",
	})

	if len(url) >= 512 {
		t.Fatalf("GenerateOAuthActionURL() length = %d, want < 512", len(url))
	}
}
