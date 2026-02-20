package admin

import "testing"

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
