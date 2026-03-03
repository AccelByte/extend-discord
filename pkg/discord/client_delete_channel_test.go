// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoleClient_DeleteChannel(t *testing.T) {
	var gotMethod, gotPath string
	// Discord DELETE /channels returns 200 with the deleted channel object
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"123456789","type":2}`))
	}))
	defer server.Close()

	client := NewRoleClientWithBaseURL("test-token", server.URL)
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"code": 10003, "message": "Unknown Channel"}`))
	}))
	defer server.Close()

	client := NewRoleClientWithBaseURL("test-token", server.URL)
	err := client.DeleteChannel(context.Background(), "999")
	if err != nil {
		t.Fatalf("DeleteChannel() for missing channel should not error, got %v", err)
	}
}

func TestRoleClient_DeleteChannel_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"message": "internal error"}`))
	}))
	defer server.Close()

	client := NewRoleClientWithBaseURL("test-token", server.URL)
	err := client.DeleteChannel(context.Background(), "123")
	if err == nil {
		t.Fatal("DeleteChannel() expected error for 500, got nil")
	}
}
