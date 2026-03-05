package discord

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRoleClientDisconnectUserFromVoiceSuccess(t *testing.T) {
	client := NewRoleClient("bot-token")
	client.baseURL = "https://discord.example"
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPatch {
				t.Fatalf("method = %s, want PATCH", r.Method)
			}
			if r.URL.String() != "https://discord.example/guilds/guild-1/members/user-1" {
				t.Fatalf("url = %s, want https://discord.example/guilds/guild-1/members/user-1", r.URL.String())
			}

			var payload struct {
				ChannelID *string `json:"channel_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if payload.ChannelID != nil {
				t.Fatalf("channel_id = %v, want nil", *payload.ChannelID)
			}

			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	if err := client.DisconnectUserFromVoice(context.Background(), "guild-1", "user-1"); err != nil {
		t.Fatalf("DisconnectUserFromVoice() error = %v", err)
	}
}

func TestRoleClientDisconnectUserFromVoiceError(t *testing.T) {
	client := NewRoleClient("bot-token")
	client.baseURL = "https://discord.example"
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Body:       io.NopCloser(strings.NewReader(`{"message":"bad request"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	if err := client.DisconnectUserFromVoice(context.Background(), "guild-1", "user-1"); err == nil {
		t.Fatal("DisconnectUserFromVoice() expected error, got nil")
	}
}

func TestNewRoleClient_DefaultTimeout(t *testing.T) {
	client := NewRoleClient("bot-token")
	if client.httpClient == nil {
		t.Fatal("httpClient is nil")
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Fatalf("httpClient.Timeout = %v, want %v", client.httpClient.Timeout, 10*time.Second)
	}
}

func TestNewRoleClientWithBaseURL_DefaultTimeout(t *testing.T) {
	client := NewRoleClientWithBaseURL("bot-token", "https://discord.example")
	if client.httpClient == nil {
		t.Fatal("httpClient is nil")
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Fatalf("httpClient.Timeout = %v, want %v", client.httpClient.Timeout, 10*time.Second)
	}
}
