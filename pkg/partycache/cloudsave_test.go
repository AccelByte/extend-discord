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
	onPost      func(input *admin_game_record.AdminPostGameRecordHandlerV1Params, svc *fakeGameRecordService)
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
	if f.onPost != nil {
		f.onPost(input, f)
	}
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

	if svc.lastPostKey != RecordKey {
		t.Fatalf("record key = %q, want %q", svc.lastPostKey, RecordKey)
	}
	if len(svc.records) != 1 {
		t.Fatalf("record count = %d, want 1", len(svc.records))
	}
}

func TestCloudSavePartyCache_StoresMultiplePartiesInSingleRecord(t *testing.T) {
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

	voiceChannelID1, err := cache.GetPartyVoiceChannelID(context.Background(), "party-1")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID(party-1) error = %v", err)
	}
	if voiceChannelID1 != "voice-1" {
		t.Fatalf("GetPartyVoiceChannelID(party-1) = %q, want %q", voiceChannelID1, "voice-1")
	}

	voiceChannelID2, err := cache.GetPartyVoiceChannelID(context.Background(), "party-2")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID(party-2) error = %v", err)
	}
	if voiceChannelID2 != "voice-2" {
		t.Fatalf("GetPartyVoiceChannelID(party-2) = %q, want %q", voiceChannelID2, "voice-2")
	}

	if svc.lastPostKey != RecordKey {
		t.Fatalf("record key = %q, want %q", svc.lastPostKey, RecordKey)
	}
	if len(svc.records) != 1 {
		t.Fatalf("record count = %d, want 1", len(svc.records))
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

func TestCloudSavePartyCache_SetPartyMetadata_RetriesOnVersionGuardMismatch(t *testing.T) {
	svc := &fakeGameRecordService{}
	clobbered := false
	svc.onPost = func(_ *admin_game_record.AdminPostGameRecordHandlerV1Params, f *fakeGameRecordService) {
		if clobbered {
			return
		}
		clobbered = true
		f.records[RecordKey] = &partyCacheRecord{
			Version: recordVersion,
			Parties: map[string]*partyMetadataRecord{},
		}
	}

	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	if err = cache.SetPartyMetadata(context.Background(), "party-1", "guild-1", "voice-1", "leader-1"); err != nil {
		t.Fatalf("SetPartyMetadata() error = %v", err)
	}

	if svc.postCalls < 2 {
		t.Fatalf("post calls = %d, want at least 2 due to retry", svc.postCalls)
	}
}

func TestCloudSavePartyCache_SetPartyMetadata_FailsAfterMaxRetries(t *testing.T) {
	svc := &fakeGameRecordService{}
	svc.onPost = func(_ *admin_game_record.AdminPostGameRecordHandlerV1Params, f *fakeGameRecordService) {
		f.records[RecordKey] = &partyCacheRecord{
			Version: recordVersion,
			Parties: map[string]*partyMetadataRecord{},
		}
	}

	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	err = cache.SetPartyMetadata(context.Background(), "party-1", "guild-1", "voice-1", "leader-1")
	if err == nil {
		t.Fatal("SetPartyMetadata() expected error, got nil")
	}
}
