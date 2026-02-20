package discord

import "testing"

func TestResolveCategory_ByID(t *testing.T) {
	t.Parallel()

	channels := []Channel{
		{ID: "1463769959627755636", Type: 4, Name: "Parties"},
		{ID: "1463769959627755637", Type: 2, Name: "General Voice"},
	}

	resolvedID, createName, err := resolveCategory(channels, "1463769959627755636")
	if err != nil {
		t.Fatalf("resolveCategory() error = %v", err)
	}
	if resolvedID != "1463769959627755636" {
		t.Fatalf("resolveCategory() resolvedID = %q, want %q", resolvedID, "1463769959627755636")
	}
	if createName != "" {
		t.Fatalf("resolveCategory() createName = %q, want empty", createName)
	}
}

func TestResolveCategory_ByName(t *testing.T) {
	t.Parallel()

	channels := []Channel{{ID: "cat-1", Type: 4, Name: "Parties"}}

	resolvedID, createName, err := resolveCategory(channels, "parties")
	if err != nil {
		t.Fatalf("resolveCategory() error = %v", err)
	}
	if resolvedID != "cat-1" {
		t.Fatalf("resolveCategory() resolvedID = %q, want %q", resolvedID, "cat-1")
	}
	if createName != "" {
		t.Fatalf("resolveCategory() createName = %q, want empty", createName)
	}
}

func TestResolveCategory_UnknownIDReturnsError(t *testing.T) {
	t.Parallel()

	channels := []Channel{{ID: "cat-1", Type: 4, Name: "Parties"}}

	_, _, err := resolveCategory(channels, "1463769959627755636")
	if err == nil {
		t.Fatal("resolveCategory() expected error for unknown category ID, got nil")
	}
}

func TestResolveCategory_UnknownNameCreatesCategory(t *testing.T) {
	t.Parallel()

	channels := []Channel{{ID: "cat-1", Type: 4, Name: "Parties"}}

	resolvedID, createName, err := resolveCategory(channels, "New Category")
	if err != nil {
		t.Fatalf("resolveCategory() error = %v", err)
	}
	if resolvedID != "" {
		t.Fatalf("resolveCategory() resolvedID = %q, want empty", resolvedID)
	}
	if createName != "New Category" {
		t.Fatalf("resolveCategory() createName = %q, want %q", createName, "New Category")
	}
}

func TestIsLikelyDiscordID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value string
		want  bool
	}{
		{value: "1463769959627755636", want: true},
		{value: "12345", want: false},
		{value: "parties", want: false},
		{value: "146376995962775563a", want: false},
	}

	for _, tt := range tests {
		got := isLikelyDiscordID(tt.value)
		if got != tt.want {
			t.Fatalf("isLikelyDiscordID(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}
