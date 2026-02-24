package discord

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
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

func TestRoleClientCreateGuildRoleSuccess(t *testing.T) {
	client := NewRoleClient("bot-token")
	client.baseURL = "https://discord.example"
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s, want POST", r.Method)
			}
			if r.URL.String() != "https://discord.example/guilds/guild-1/roles" {
				t.Fatalf("url = %s, want https://discord.example/guilds/guild-1/roles", r.URL.String())
			}

			var payload map[string]string
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if payload["name"] != "Clan · Alpha" {
				t.Fatalf("role name = %q, want %q", payload["name"], "Clan · Alpha")
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"id":"role-1","name":"Clan · Alpha"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	roleID, err := client.CreateGuildRole(context.Background(), "guild-1", "Clan · Alpha")
	if err != nil {
		t.Fatalf("CreateGuildRole() error = %v", err)
	}
	if roleID != "role-1" {
		t.Fatalf("CreateGuildRole() roleID = %q, want %q", roleID, "role-1")
	}
}

func TestRoleClientDeleteGuildRoleSuccess(t *testing.T) {
	client := NewRoleClient("bot-token")
	client.baseURL = "https://discord.example"
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodDelete {
				t.Fatalf("method = %s, want DELETE", r.Method)
			}
			if r.URL.String() != "https://discord.example/guilds/guild-1/roles/role-1" {
				t.Fatalf("url = %s, want https://discord.example/guilds/guild-1/roles/role-1", r.URL.String())
			}
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	if err := client.DeleteGuildRole(context.Background(), "guild-1", "role-1"); err != nil {
		t.Fatalf("DeleteGuildRole() error = %v", err)
	}
}
