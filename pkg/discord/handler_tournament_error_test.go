package discord

import (
	"errors"
	"testing"

	"extend-discord/pkg/tournament"
)

func TestTournamentErrorMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		fallback string
		want     string
	}{
		{
			name:     "uses already registered message for conflict status",
			err:      &tournament.APIError{StatusCode: 409, Body: `{"code":409,"message":"conflict"}`},
			fallback: "Registration failed.",
			want:     "You are already registered for this tournament.",
		},
		{
			name:     "uses already registered message from 500 response body",
			err:      &tournament.APIError{StatusCode: 500, Body: `{"code":13, "message":"failed to register participant: already registered for this tournament", "details":[]}`},
			fallback: "Registration failed.",
			want:     "You are already registered for this tournament.",
		},
		{
			name:     "uses fallback for unknown api error",
			err:      &tournament.APIError{StatusCode: 500, Body: `{"code":500,"message":"internal"}`},
			fallback: "Registration failed.",
			want:     "Registration failed. Please try again later.",
		},
		{
			name:     "uses fallback for non api error",
			err:      errors.New("boom"),
			fallback: "Registration failed.",
			want:     "Registration failed. Please try again later.",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tournamentErrorMessage(tt.fallback, tt.err)
			if got != tt.want {
				t.Fatalf("tournamentErrorMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}
