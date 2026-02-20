package discord

import (
	"errors"
	"testing"
)

func TestIsUserNotConnectedToVoiceError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "discord code 40032",
			err:  errors.New("move user to voice channel failed (status 400): {\"message\": \"Target user is not connected to voice.\", \"code\": 40032}"),
			want: true,
		},
		{
			name: "message match only",
			err:  errors.New("Target user is not connected to voice."),
			want: true,
		},
		{
			name: "different error",
			err:  errors.New("missing access"),
			want: false,
		},
		{
			name: "nil",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isUserNotConnectedToVoiceError(tt.err)
			if got != tt.want {
				t.Fatalf("isUserNotConnectedToVoiceError() = %v, want %v", got, tt.want)
			}
		})
	}
}
