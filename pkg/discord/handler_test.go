// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"extend-discord/pkg/config"
	"extend-discord/pkg/usertoken"
	"extend-discord/pkg/workflow"
)

// Test key pair for testing (generated specifically for tests).
var (
	testPublicKey    ed25519.PublicKey
	testPrivateKey   ed25519.PrivateKey
	testPublicKeyHex string
)

func init() {
	// Generate a deterministic key pair for testing
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i)
	}
	testPrivateKey = ed25519.NewKeyFromSeed(seed)
	testPublicKey = testPrivateKey.Public().(ed25519.PublicKey)
	testPublicKeyHex = hex.EncodeToString(testPublicKey)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func signRequest(timestamp string, body []byte) string {
	message := append([]byte(timestamp), body...)
	signature := ed25519.Sign(testPrivateKey, message)
	return hex.EncodeToString(signature)
}

type fakePartySessionOps struct {
	joinErr          error
	leaveErr         error
	kickErr          error
	kickWarning      string
	lastKickActorID  string
	lastKickTargetID string
}

func (f *fakePartySessionOps) JoinUsersParty(_ context.Context, _, _ string) error {
	return f.joinErr
}

func (f *fakePartySessionOps) LeaveOwnParty(_ context.Context, _ string) error {
	return f.leaveErr
}

func (f *fakePartySessionOps) KickFromOwnParty(
	_ context.Context,
	actorUserID, targetUserID, _, _ string,
) (string, error) {
	f.lastKickActorID = actorUserID
	f.lastKickTargetID = targetUserID
	return f.kickWarning, f.kickErr
}

func TestNewVerifier(t *testing.T) {
	tests := []struct {
		name      string
		publicKey string
		wantErr   bool
	}{
		{"valid key", testPublicKeyHex, false},
		{"too short", "abc123", true},
		{"invalid hex", "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewVerifier(tt.publicKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewVerifier() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVerifier_Verify(t *testing.T) {
	verifier, _ := NewVerifier(testPublicKeyHex)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	body := []byte(`{"type":1}`)

	tests := []struct {
		name      string
		signature string
		timestamp string
		body      []byte
		wantErr   error
	}{
		{
			name:      "valid signature",
			signature: signRequest(timestamp, body),
			timestamp: timestamp,
			body:      body,
			wantErr:   nil,
		},
		{
			name:      "missing signature",
			signature: "",
			timestamp: timestamp,
			body:      body,
			wantErr:   ErrMissingSignature,
		},
		{
			name:      "missing timestamp",
			signature: signRequest(timestamp, body),
			timestamp: "",
			body:      body,
			wantErr:   ErrMissingTimestamp,
		},
		{
			name: "invalid signature",
			signature: "0000000000000000000000000000000000000000000000000000000000000000" +
				"0000000000000000000000000000000000000000000000000000000000000000",
			timestamp: timestamp,
			body:      body,
			wantErr:   ErrInvalidSignature,
		},
		{
			name:      "old timestamp",
			signature: signRequest("0", body),
			timestamp: "0",
			body:      body,
			wantErr:   ErrTimestampTooOld,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifier.Verify(tt.signature, tt.timestamp, tt.body)
			if err != tt.wantErr {
				t.Errorf("Verify() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHandler_Ping(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	body := []byte(`{"type":1}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Type != InteractionResponseTypePong {
		t.Errorf("wrong response type: got %v want %v", response.Type, InteractionResponseTypePong)
	}
}

func TestHandler_PingCommand(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "ping",
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Type != InteractionResponseTypeChannelMessageWithSource {
		t.Errorf("wrong response type: got %v want %v",
			response.Type, InteractionResponseTypeChannelMessageWithSource)
	}

	if response.Data == nil || response.Data.Content != "Pong! \U0001F3D3" {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_InvalidSignature(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	body := []byte(`{"type":1}`)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, "invalid")
	req.Header.Set(HeaderTimestamp, strconv.FormatInt(time.Now().Unix(), 10))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusUnauthorized)
	}
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/discord/interactions", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusMethodNotAllowed)
	}
}

func TestHandler_MissingSignatureHeaders(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	body := []byte(`{"type":1}`)

	// Test missing both headers
	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusUnauthorized)
	}
}

func TestHandler_UnknownCommand(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "unknowncommand",
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Unknown command" {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_PartyCreateSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "create",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "member1", Type: 6, Value: "111"},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Party feature is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestCreatePartyMemberOptions(t *testing.T) {
	tests := []struct {
		name        string
		interaction *Interaction
		wantLen     int
		wantFirst   string
	}{
		{
			name: "legacy create-party options",
			interaction: &Interaction{
				Data: &InteractionData{
					Name: "create-party",
					Options: []InteractionDataOption{
						{Name: "member1", Type: 6, Value: "111"},
						{Name: "member2", Type: 6, Value: "222"},
					},
				},
			},
			wantLen:   2,
			wantFirst: "member1",
		},
		{
			name: "party create subcommand options",
			interaction: &Interaction{
				Data: &InteractionData{
					Name: "party",
					Options: []InteractionDataOption{
						{
							Name: "create",
							Type: 1,
							Options: []InteractionDataOption{
								{Name: "member1", Type: 6, Value: "111"},
								{Name: "member2", Type: 6, Value: "222"},
							},
						},
					},
				},
			},
			wantLen:   2,
			wantFirst: "member1",
		},
		{
			name:        "nil interaction",
			interaction: nil,
			wantLen:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := createPartyMemberOptions(tt.interaction)
			if len(got) != tt.wantLen {
				t.Fatalf("createPartyMemberOptions() len = %d, want %d", len(got), tt.wantLen)
			}
			if tt.wantLen > 0 && got[0].Name != tt.wantFirst {
				t.Fatalf("createPartyMemberOptions() first option = %q, want %q", got[0].Name, tt.wantFirst)
			}
		})
	}
}

func TestHandler_ClanRequestSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "clan",
			Options: []InteractionDataOption{
				{
					Name: "request-discord-sync",
					Type: 1,
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Clan Discord sync is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_ClanCreateSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "clan",
			Options: []InteractionDataOption{
				{
					Name: "create",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "name", Type: 3, Value: "Alpha"},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Clan Discord sync is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHasClanAdminPermission(t *testing.T) {
	tests := []struct {
		name        string
		interaction *Interaction
		want        bool
	}{
		{
			name: "administrator permission",
			interaction: &Interaction{
				Member: &Member{Permissions: "8"},
			},
			want: true,
		},
		{
			name: "manage roles permission",
			interaction: &Interaction{
				Member: &Member{Permissions: "268435456"},
			},
			want: true,
		},
		{
			name: "no required permission",
			interaction: &Interaction{
				Member: &Member{Permissions: "1024"},
			},
			want: false,
		},
		{
			name:        "missing member",
			interaction: &Interaction{},
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasClanAdminPermission(tt.interaction); got != tt.want {
				t.Fatalf("hasClanAdminPermission() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPartyTargetDiscordUserID(t *testing.T) {
	interaction := &Interaction{
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "join",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "user", Type: 6, Value: "12345"},
					},
				},
			},
		},
	}

	got, ok := partyTargetDiscordUserID(interaction, "join")
	if !ok {
		t.Fatal("partyTargetDiscordUserID() ok = false, want true")
	}
	if got != "12345" {
		t.Fatalf("partyTargetDiscordUserID() = %q, want %q", got, "12345")
	}
}

func TestHandler_PartyJoinSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "join",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "user", Type: 6, Value: "111"},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Party feature is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_PartyLeaveSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "leave",
					Type: 1,
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Party feature is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_PartyKickSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "kick",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "user", Type: 6, Value: "111"},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Party feature is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_PartyInviteSubcommandRoutes(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "invite",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "user", Type: 6, Value: "111"},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil || response.Data.Content != "Party feature is not configured. Please contact an administrator." {
		t.Errorf("wrong response content: got %v", response.Data)
	}
}

func TestHandler_PartyLeaveAuthRequiredReturnsOAuthButton(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	handler.partySessionOps = &fakePartySessionOps{leaveErr: usertoken.ErrUserAuthRequired}
	handler.partyUserResolver = func(_ context.Context, _ string) (string, error) {
		return "ags-user-1", nil
	}
	handler.partyConfigGetter = func() *config.PartyCloudSaveConfig {
		return &config.PartyCloudSaveConfig{Enabled: true}
	}
	handler.SetLinkHandler(NewLinkHandler(&LinkConfig{
		ClientID:    "123456789012345678",
		RedirectURI: "https://example.com/callback",
		StateSecret: "test-secret",
	}, nil, testLogger()))

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Member: &Member{
			User: &User{ID: "discord-user-1"},
		},
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{Name: "leave", Type: 1},
			},
		},
	}

	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Data == nil {
		t.Fatalf("response data is nil")
	}
	if !strings.Contains(response.Data.Content, "Authorization required") {
		t.Fatalf("response content = %q, want authorization hint", response.Data.Content)
	}
	if len(response.Data.Components) == 0 || len(response.Data.Components[0].Components) == 0 {
		t.Fatalf("response components missing OAuth button")
	}
	button := response.Data.Components[0].Components[0]
	if button.Style != ButtonStyleLink {
		t.Fatalf("button style = %d, want link style", button.Style)
	}
	if !strings.Contains(button.URL, "discord.com/oauth2/authorize") {
		t.Fatalf("button URL = %q, want Discord OAuth URL", button.URL)
	}
}

func TestHandler_PartyKickSelfKickMessage(t *testing.T) {
	handler, err := NewHandler(testPublicKeyHex, testLogger())
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	handler.partySessionOps = &fakePartySessionOps{kickErr: workflow.ErrSelfKickNotAllowed}
	handler.partyUserResolver = func(_ context.Context, discordID string) (string, error) {
		if discordID == "discord-user-1" {
			return "ags-user-1", nil
		}
		return "ags-user-2", nil
	}
	handler.partyConfigGetter = func() *config.PartyCloudSaveConfig {
		return &config.PartyCloudSaveConfig{Enabled: true}
	}

	interaction := Interaction{
		ID:   "123",
		Type: InteractionTypeApplicationCommand,
		Member: &Member{
			User: &User{ID: "discord-user-1"},
		},
		GuildID: "guild-1",
		Data: &InteractionData{
			Name: "party",
			Options: []InteractionDataOption{
				{
					Name: "kick",
					Type: 1,
					Options: []InteractionDataOption{
						{Name: "user", Type: 6, Value: "discord-user-2"},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(interaction)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signRequest(timestamp, body)

	req := httptest.NewRequest(http.MethodPost, "/discord/interactions", bytes.NewReader(body))
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set(HeaderTimestamp, timestamp)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rr.Code, http.StatusOK)
	}

	var response InteractionResponse
	if err = json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if response.Data == nil || response.Data.Content != "You cannot kick yourself. Use /party leave." {
		t.Fatalf("response content = %v, want self-kick guidance", response.Data)
	}
}
