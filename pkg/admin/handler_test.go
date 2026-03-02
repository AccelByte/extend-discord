package admin

import (
	"testing"
)

func TestExtractGroupIDFromPath(t *testing.T) {
	h := &Handler{}

	tests := []struct {
		name   string
		path   string
		action string
		want   string
	}{
		{
			name:   "extracts group ID for approve",
			path:   "/discord/admin/api/clan-sync/group-uuid-123/approve",
			action: "/approve",
			want:   "group-uuid-123",
		},
		{
			name:   "extracts group ID for reject",
			path:   "/discord/admin/api/clan-sync/abc-def/reject",
			action: "/reject",
			want:   "abc-def",
		},
		{
			name:   "extracts group ID for revoke",
			path:   "/discord/admin/api/clan-sync/some-id/revoke",
			action: "/revoke",
			want:   "some-id",
		},
		{
			name:   "returns empty for missing clan-sync prefix",
			path:   "/discord/admin/api/other/group-id/approve",
			action: "/approve",
			want:   "",
		},
		{
			name:   "returns empty for missing action",
			path:   "/discord/admin/api/clan-sync/group-id",
			action: "/approve",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := h.extractGroupIDFromPath(tt.path, tt.action)
			if got != tt.want {
				t.Fatalf("extractGroupIDFromPath(%q, %q) = %q, want %q", tt.path, tt.action, got, tt.want)
			}
		})
	}
}

func TestValidatePartyConfigRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     UpdatePartyConfigRequest
		wantErr bool
	}{
		{
			name: "rejects empty session template name",
			req: UpdatePartyConfigRequest{
				Enabled:              true,
				SessionTemplateName:  "   ",
				VoiceChannelCategory: "Parties",
			},
			wantErr: true,
		},
		{
			name: "rejects empty voice channel category",
			req: UpdatePartyConfigRequest{
				Enabled:              true,
				SessionTemplateName:  "party-template",
				VoiceChannelCategory: "\t",
			},
			wantErr: true,
		},
		{
			name: "accepts valid request",
			req: UpdatePartyConfigRequest{
				Enabled:              true,
				SessionTemplateName:  "party-template",
				VoiceChannelCategory: "Parties",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePartyConfigRequest(tt.req)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
