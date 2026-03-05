// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package tournament

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestListTournaments(t *testing.T) {
	expected := ListTournamentsResponse{
		Tournaments: []Tournament{
			{TournamentID: "t1", Name: "Weekly Cup", Status: 2},
			{TournamentID: "t2", Name: "Monthly Finals", Status: 3},
		},
		TotalCount: 2,
	}

	client := NewClient("https://tournament.example", "test-ns")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}
			if got := r.URL.Path; got != "/v1/public/namespace/test-ns/tournaments" {
				t.Errorf("unexpected path: %s", got)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer my-token" {
				t.Errorf("expected Authorization header 'Bearer my-token', got %q", got)
			}
			payload, err := json.Marshal(expected)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	resp, err := client.ListTournaments(context.Background(), 0, 0, 0, "my-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Tournaments) != 2 {
		t.Fatalf("expected 2 tournaments, got %d", len(resp.Tournaments))
	}
	if resp.Tournaments[0].TournamentID != "t1" {
		t.Errorf("expected tournament ID t1, got %s", resp.Tournaments[0].TournamentID)
	}
	if resp.Tournaments[1].Name != "Monthly Finals" {
		t.Errorf("expected tournament name Monthly Finals, got %s", resp.Tournaments[1].Name)
	}
	if resp.TotalCount != 2 {
		t.Errorf("expected total count 2, got %d", resp.TotalCount)
	}
}

func TestGetTournament(t *testing.T) {
	expected := GetTournamentResponse{
		Tournament: Tournament{
			TournamentID:    "tour-123",
			Name:            "Grand Championship",
			Description:     "A big tournament",
			MaxParticipants: 64,
			Status:          2,
		},
	}

	client := NewClient("https://tournament.example", "test-ns")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}
			if got := r.URL.Path; got != "/v1/public/namespace/test-ns/tournaments/tour-123" {
				t.Errorf("unexpected path: %s", got)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer my-token" {
				t.Errorf("expected Authorization header 'Bearer my-token', got %q", got)
			}
			payload, err := json.Marshal(expected)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	tournament, err := client.GetTournament(context.Background(), "tour-123", "my-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tournament.TournamentID != "tour-123" {
		t.Errorf("expected tournament ID tour-123, got %s", tournament.TournamentID)
	}
	if tournament.Name != "Grand Championship" {
		t.Errorf("expected name Grand Championship, got %s", tournament.Name)
	}
	if tournament.MaxParticipants != 64 {
		t.Errorf("expected max participants 64, got %d", tournament.MaxParticipants)
	}
}

func TestRegister(t *testing.T) {
	expected := RegisterResponse{
		Participant: Participant{
			ParticipantID: "p-001",
			UserID:        "user-abc",
			Username:      "player1",
			DisplayName:   "Player One",
			TournamentID:  "tour-123",
		},
	}

	client := NewClient("https://tournament.example", "test-ns")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if got := r.URL.Path; got != "/v1/public/namespace/test-ns/tournaments/tour-123/register" {
				t.Errorf("unexpected path: %s", got)
			}
			authHeader := r.Header.Get("Authorization")
			if authHeader != "Bearer my-token" {
				t.Errorf("expected Authorization header 'Bearer my-token', got %q", authHeader)
			}
			payload, err := json.Marshal(expected)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	participant, err := client.Register(context.Background(), "tour-123", "my-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if participant.ParticipantID != "p-001" {
		t.Errorf("expected participant ID p-001, got %s", participant.ParticipantID)
	}
	if participant.UserID != "user-abc" {
		t.Errorf("expected user ID user-abc, got %s", participant.UserID)
	}
	if participant.DisplayName != "Player One" {
		t.Errorf("expected display name Player One, got %s", participant.DisplayName)
	}
}

func TestAPIError(t *testing.T) {
	client := NewClient("https://tournament.example", "test-ns")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewBufferString(`{"error":"tournament not found"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	_, err := client.GetTournament(context.Background(), "nonexistent", "my-token")
	if err == nil {
		t.Fatal("expected error for 404 response, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("expected status code 404, got %d", apiErr.StatusCode)
	}
	if apiErr.Body != `{"error":"tournament not found"}` {
		t.Errorf("unexpected error body: %s", apiErr.Body)
	}
}

func TestStatusName(t *testing.T) {
	tests := []struct {
		status int32
		want   string
	}{
		{1, "Draft"},
		{2, "Open for Registration"},
		{3, "In Progress"},
		{4, "Completed"},
		{5, "Cancelled"},
		{0, "Unknown"},
		{99, "Unknown"},
	}

	for _, tt := range tests {
		got := StatusName(tt.status)
		if got != tt.want {
			t.Errorf("StatusName(%d) = %q, want %q", tt.status, got, tt.want)
		}
	}
}
