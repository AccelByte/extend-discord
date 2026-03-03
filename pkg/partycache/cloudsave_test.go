package partycache

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

// fakeGameRecordService simulates CloudSave array-append on POST and full-replace on PUT.
type fakeGameRecordService struct {
	records   map[string]map[string]interface{}
	postCalls int
	putCalls  int
	getCalls  int
}

func newFakeService() *fakeGameRecordService {
	return &fakeGameRecordService{records: make(map[string]map[string]interface{})}
}

func (f *fakeGameRecordService) AdminGetGameRecordHandlerV1Short(
	input *admin_game_record.AdminGetGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	f.getCalls++
	value, ok := f.records[input.Key]
	if !ok {
		return nil, admin_game_record.NewAdminGetGameRecordHandlerV1NotFound()
	}
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: value}, nil
}

func (f *fakeGameRecordService) AdminPostGameRecordHandlerV1Short(
	input *admin_game_record.AdminPostGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	f.postCalls++
	// Simulate CloudSave array-append: merge top-level keys, append arrays
	bodyBytes, _ := json.Marshal(input.Body)
	var incoming map[string]interface{}
	json.Unmarshal(bodyBytes, &incoming)

	existing, ok := f.records[input.Key]
	if !ok {
		f.records[input.Key] = incoming
		return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: incoming}, nil
	}

	// Append array fields
	for k, v := range incoming {
		if incomingArr, isArr := v.([]interface{}); isArr {
			if existingArr, hasArr := existing[k].([]interface{}); hasArr {
				existing[k] = append(existingArr, incomingArr...)
			} else {
				existing[k] = v
			}
		} else {
			existing[k] = v
		}
	}
	f.records[input.Key] = existing
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: existing}, nil
}

func (f *fakeGameRecordService) AdminPutGameRecordHandlerV1Short(
	input *admin_game_record.AdminPutGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	f.putCalls++
	bodyBytes, _ := json.Marshal(input.Body)
	var value map[string]interface{}
	json.Unmarshal(bodyBytes, &value)
	f.records[input.Key] = value
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: value}, nil
}

func TestCloudSavePartyCache_SetAndGetVoiceChannelID(t *testing.T) {
	svc := newFakeService()
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	err = cache.SetPartyMetadata(context.Background(), "party-1", "voice-1", "leader-1")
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
}

func TestCloudSavePartyCache_AppendMultipleParties(t *testing.T) {
	svc := newFakeService()
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	_ = cache.SetPartyMetadata(context.Background(), "party-1", "voice-1", "leader-1")
	_ = cache.SetPartyMetadata(context.Background(), "party-2", "voice-2", "leader-2")

	// Should have only 1 CloudSave key (centralized)
	if len(svc.records) != 1 {
		t.Fatalf("record count = %d, want 1 (centralized)", len(svc.records))
	}

	// Both parties retrievable
	vc1, _ := cache.GetPartyVoiceChannelID(context.Background(), "party-1")
	vc2, _ := cache.GetPartyVoiceChannelID(context.Background(), "party-2")
	if vc1 != "voice-1" {
		t.Fatalf("party-1 voice = %q, want %q", vc1, "voice-1")
	}
	if vc2 != "voice-2" {
		t.Fatalf("party-2 voice = %q, want %q", vc2, "voice-2")
	}

	// Should have used 2 POST calls (appends)
	if svc.postCalls != 2 {
		t.Fatalf("post calls = %d, want 2", svc.postCalls)
	}
}

func TestCloudSavePartyCache_GetAllParties(t *testing.T) {
	svc := newFakeService()
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	_ = cache.SetPartyMetadata(context.Background(), "party-1", "voice-1", "leader-1")
	_ = cache.SetPartyMetadata(context.Background(), "party-2", "voice-2", "leader-2")

	parties, err := cache.GetAllParties(context.Background())
	if err != nil {
		t.Fatalf("GetAllParties() error = %v", err)
	}
	if len(parties) != 2 {
		t.Fatalf("GetAllParties() count = %d, want 2", len(parties))
	}
}

func TestCloudSavePartyCache_GetAllParties_EmptyReturnsNil(t *testing.T) {
	svc := newFakeService()
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	parties, err := cache.GetAllParties(context.Background())
	if err != nil {
		t.Fatalf("GetAllParties() error = %v", err)
	}
	if parties != nil {
		t.Fatalf("GetAllParties() = %v, want nil", parties)
	}
}

func TestCloudSavePartyCache_ReplaceAllParties(t *testing.T) {
	svc := newFakeService()
	cache, err := NewCloudSavePartyCache(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSavePartyCache() error = %v", err)
	}

	_ = cache.SetPartyMetadata(context.Background(), "party-1", "voice-1", "leader-1")
	_ = cache.SetPartyMetadata(context.Background(), "party-2", "voice-2", "leader-2")

	// Replace with only party-1 (simulating party-2 was removed)
	remaining := []PartyEntry{{PartyID: "party-1", VoiceChannelID: "voice-1", LeaderDiscordID: "leader-1"}}
	err = cache.ReplaceAllParties(context.Background(), remaining)
	if err != nil {
		t.Fatalf("ReplaceAllParties() error = %v", err)
	}

	// Verify party-2 is gone
	parties, _ := cache.GetAllParties(context.Background())
	if len(parties) != 1 {
		t.Fatalf("after replace, count = %d, want 1", len(parties))
	}
	if parties[0].PartyID != "party-1" {
		t.Fatalf("remaining party = %q, want %q", parties[0].PartyID, "party-1")
	}

	// Should have used PUT
	if svc.putCalls != 1 {
		t.Fatalf("put calls = %d, want 1", svc.putCalls)
	}
}

func TestCloudSavePartyCache_GetNotFound(t *testing.T) {
	svc := newFakeService()
	cache, _ := NewCloudSavePartyCache(svc, "test-ns")

	voiceChannelID, err := cache.GetPartyVoiceChannelID(context.Background(), "party-404")
	if err != nil {
		t.Fatalf("GetPartyVoiceChannelID() error = %v", err)
	}
	if voiceChannelID != "" {
		t.Fatalf("GetPartyVoiceChannelID() = %q, want empty", voiceChannelID)
	}
}

func TestCloudSavePartyCache_SetPartyMetadata_RequiresPartyID(t *testing.T) {
	svc := newFakeService()
	cache, _ := NewCloudSavePartyCache(svc, "test-ns")

	err := cache.SetPartyMetadata(context.Background(), "", "voice-1", "leader-1")
	if err == nil {
		t.Fatal("SetPartyMetadata() expected error for empty partyID, got nil")
	}
}
