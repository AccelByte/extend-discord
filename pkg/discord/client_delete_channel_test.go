// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRoleClient_DeleteChannel(t *testing.T) {
	var gotMethod, gotPath string
	client := NewRoleClientWithBaseURL("test-token", "https://discord.example")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"id":"123456789","type":2}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := client.DeleteChannel(context.Background(), "123456789")
	if err != nil {
		t.Fatalf("DeleteChannel() error = %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Fatalf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/channels/123456789" {
		t.Fatalf("path = %q, want /channels/123456789", gotPath)
	}
}

func TestRoleClient_DeleteChannel_NotFound(t *testing.T) {
	client := NewRoleClientWithBaseURL("test-token", "https://discord.example")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader(`{"code": 10003, "message": "Unknown Channel"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	err := client.DeleteChannel(context.Background(), "999")
	if err != nil {
		t.Fatalf("DeleteChannel() for missing channel should not error, got %v", err)
	}
}

func TestRoleClient_DeleteChannel_ServerError(t *testing.T) {
	client := NewRoleClientWithBaseURL("test-token", "https://discord.example")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader(`{"message": "internal error"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	err := client.DeleteChannel(context.Background(), "123")
	if err == nil {
		t.Fatal("DeleteChannel() expected error for 500, got nil")
	}
}
