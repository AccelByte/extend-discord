package partycache

import (
	"context"
	"testing"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

type fakeGameRecordService struct {
	records     map[string]interface{}
	lastPostKey string
	postCalls   int
}

func (f *fakeGameRecordService) AdminGetGameRecordHandlerV1Short(
	input *admin_game_record.AdminGetGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	if f.records == nil {
		f.records = make(map[string]interface{})
	}
	value, ok := f.records[input.Key]
	if !ok {
		return nil, admin_game_record.NewAdminGetGameRecordHandlerV1NotFound()
	}
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: value}, nil
}

func (f *fakeGameRecordService) AdminPostGameRecordHandlerV1Short(
	input *admin_game_record.AdminPostGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	if f.records == nil {
		f.records = make(map[string]interface{})
	}
	f.records[input.Key] = input.Body
	f.lastPostKey = input.Key
	f.postCalls++
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: input.Body}, nil
}

func TestCloudSavePartyCache_SetAndGetVoiceChannelID(t *testing.T) {
	svc := &fakeGameRecordService{}
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	err = cache.SetPartyMetadata(context.Background(), "party-1", "guild-1", "voice-1", "leader-1")
	if err != nil {
		t.Fatalf("SetPartyMetadata() error = %v", err)
	}

	voiceChannelID, err := cache.GetPartyVoiceChannelID(context.Background(), "party-1")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID() error = %v", err)
	}
	if voiceChannelID != "voice-1" {
		t.Fatalf("GetPartyVoiceChannelID() = %q, want %q", voiceChannelID, "voice-1")
	}

	expectedKey := "extend-discord-party-v1-party-1"
	if svc.lastPostKey != expectedKey {
		t.Fatalf("record key = %q, want %q", svc.lastPostKey, expectedKey)
	}
}

func TestCloudSavePartyCache_EachPartyGetsOwnKey(t *testing.T) {
	svc := &fakeGameRecordService{}
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	if err = cache.SetPartyMetadata(context.Background(), "party-1", "guild-1", "voice-1", "leader-1"); err != nil {
		t.Fatalf("SetPartyMetadata(party-1) error = %v", err)
	}
	if err = cache.SetPartyMetadata(context.Background(), "party-2", "guild-1", "voice-2", "leader-2"); err != nil {
		t.Fatalf("SetPartyMetadata(party-2) error = %v", err)
	}

	if len(svc.records) != 2 {
		t.Fatalf("record count = %d, want 2 (one per party)", len(svc.records))
	}

	expectedKey1 := "extend-discord-party-v1-party-1"
	expectedKey2 := "extend-discord-party-v1-party-2"
	if _, ok := svc.records[expectedKey1]; !ok {
		t.Fatalf("missing record for key %q", expectedKey1)
	}
	if _, ok := svc.records[expectedKey2]; !ok {
		t.Fatalf("missing record for key %q", expectedKey2)
	}

	vc1, err := cache.GetPartyVoiceChannelID(context.Background(), "party-1")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID(party-1) error = %v", err)
	}
	if vc1 != "voice-1" {
		t.Fatalf("got %q, want %q", vc1, "voice-1")
	}

	vc2, err := cache.GetPartyVoiceChannelID(context.Background(), "party-2")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID(party-2) error = %v", err)
	}
	if vc2 != "voice-2" {
		t.Fatalf("got %q, want %q", vc2, "voice-2")
	}
}

func TestCloudSavePartyCache_GetPartyVoiceChannelID_NotFoundReturnsEmpty(t *testing.T) {
	svc := &fakeGameRecordService{}
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	voiceChannelID, err := cache.GetPartyVoiceChannelID(context.Background(), "party-404")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID() error = %v", err)
	}
	if voiceChannelID != "" {
		t.Fatalf("GetPartyVoiceChannelID() = %q, want empty", voiceChannelID)
	}
}

func TestCloudSavePartyCache_SetPartyMetadata_RequiresPartyID(t *testing.T) {
	svc := &fakeGameRecordService{}
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	err = cache.SetPartyMetadata(context.Background(), "", "guild-1", "voice-1", "leader-1")
	if err == nil {
		t.Fatal("SetPartyMetadata() expected error, got nil")
	}
}

func TestCloudSavePartyCache_SetPartyMetadata_SingleAPICall(t *testing.T) {
	svc := &fakeGameRecordService{}
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	if err = cache.SetPartyMetadata(context.Background(), "party-1", "guild-1", "voice-1", "leader-1"); err != nil {
		t.Fatalf("SetPartyMetadata() error = %v", err)
	}

	if svc.postCalls != 1 {
		t.Fatalf("post calls = %d, want 1 (no retries needed)", svc.postCalls)
	}
}
