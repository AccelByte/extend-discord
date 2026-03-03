package ags

import (
	"context"
	"fmt"
	"testing"

	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclient/party"
	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclientmodels"
)

func TestCheckPartyExists_Active(t *testing.T) {
	t.Setenv("AB_NAMESPACE", "test-ns")
	partyID := "party-123"
	active := true

	client := newTestSessionClient(&fakePartyQueryService{
		result: &sessionclientmodels.ApimodelsPartyQueryResponse{
			Data: []*sessionclientmodels.ApimodelsPartySessionResponse{
				{ID: &partyID, IsActive: &active},
			},
		},
	})

	exists, err := client.CheckPartyExists(context.Background(), "party-123")
	if err != nil {
		t.Fatalf("CheckPartyExists() error = %v", err)
	}
	if !exists {
		t.Fatal("CheckPartyExists() = false, want true")
	}
}

func TestCheckPartyExists_NotFound(t *testing.T) {
	t.Setenv("AB_NAMESPACE", "test-ns")

	client := newTestSessionClient(&fakePartyQueryService{
		result: &sessionclientmodels.ApimodelsPartyQueryResponse{
			Data: []*sessionclientmodels.ApimodelsPartySessionResponse{},
		},
	})

	exists, err := client.CheckPartyExists(context.Background(), "party-gone")
	if err != nil {
		t.Fatalf("CheckPartyExists() error = %v", err)
	}
	if exists {
		t.Fatal("CheckPartyExists() = true, want false")
	}
}

func TestCheckPartyExists_Inactive(t *testing.T) {
	t.Setenv("AB_NAMESPACE", "test-ns")
	partyID := "party-inactive"
	active := false

	client := newTestSessionClient(&fakePartyQueryService{
		result: &sessionclientmodels.ApimodelsPartyQueryResponse{
			Data: []*sessionclientmodels.ApimodelsPartySessionResponse{
				{ID: &partyID, IsActive: &active},
			},
		},
	})

	exists, err := client.CheckPartyExists(context.Background(), "party-inactive")
	if err != nil {
		t.Fatalf("CheckPartyExists() error = %v", err)
	}
	if exists {
		t.Fatal("CheckPartyExists() = true for inactive party, want false")
	}
}

func TestCheckPartyExists_Error(t *testing.T) {
	t.Setenv("AB_NAMESPACE", "test-ns")

	client := newTestSessionClient(&fakePartyQueryService{
		err: fmt.Errorf("network error"),
	})

	_, err := client.CheckPartyExists(context.Background(), "party-1")
	if err == nil {
		t.Fatal("CheckPartyExists() expected error, got nil")
	}
}

// --- test helpers ---

type fakePartyQueryService struct {
	result *sessionclientmodels.ApimodelsPartyQueryResponse
	err    error
}

func (f *fakePartyQueryService) AdminQueryPartiesShort(
	params *party.AdminQueryPartiesParams,
) (*sessionclientmodels.ApimodelsPartyQueryResponse, error) {
	return f.result, f.err
}

func newTestSessionClient(partyQuery partyQueryService) *SessionClient {
	return &SessionClient{partyQuery: partyQuery}
}
