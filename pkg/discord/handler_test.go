// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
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
