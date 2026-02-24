package clan

import (
	"context"
	"testing"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

type fakeGameRecordService struct {
	records   map[string]interface{}
	postCalls int
	onPost    func(input *admin_game_record.AdminPostGameRecordHandlerV1Params, svc *fakeGameRecordService)
}

func (f *fakeGameRecordService) AdminGetGameRecordHandlerV1Short(
	input *admin_game_record.AdminGetGameRecordHandlerV1Params,
) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error) {
	if f.records == nil {
		f.records = map[string]interface{}{}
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
		f.records = map[string]interface{}{}
	}
	f.records[input.Key] = input.Body
	f.postCalls++
	if f.onPost != nil {
		f.onPost(input, f)
	}
	return &cloudsaveclientmodels.ModelsGameRecordAdminResponse{Value: input.Body}, nil
}

func TestCloudSaveStore_UpsertAndGetSyncRequest(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}

	req := &SyncRequest{
		ABGroupID:                "group-1",
		RequestedByABUserID:      "ab-user-1",
		RequestedByDiscordUserID: "discord-1",
		Status:                   SyncRequestStatusPending,
	}
	if err = store.UpsertSyncRequest(context.Background(), req); err != nil {
		t.Fatalf("UpsertSyncRequest() error = %v", err)
	}

	got, err := store.GetSyncRequest(context.Background(), "group-1")
	if err != nil {
		t.Fatalf("GetSyncRequest() error = %v", err)
	}
	if got == nil {
		t.Fatal("GetSyncRequest() = nil, want request")
	}
	if got.Status != SyncRequestStatusPending {
		t.Fatalf("status = %q, want %q", got.Status, SyncRequestStatusPending)
	}
	if got.RequestedByDiscordUserID != "discord-1" {
		t.Fatalf("requested_by_discord_user_id = %q, want discord-1", got.RequestedByDiscordUserID)
	}
}

func TestCloudSaveStore_AddAndRemoveWhitelistEntry(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}

	entry := SyncedClan{
		ABGroupID:       "group-1",
		DiscordRoleID:   "role-1",
		GroupNameCached: "Clan One",
		ApprovedAt:      "2026-02-23T00:00:00Z",
	}
	if err = store.AddWhitelistEntry(context.Background(), entry); err != nil {
		t.Fatalf("AddWhitelistEntry() error = %v", err)
	}

	whitelist, err := store.LoadWhitelist(context.Background())
	if err != nil {
		t.Fatalf("LoadWhitelist() error = %v", err)
	}
	if len(whitelist.SyncedClans) != 1 {
		t.Fatalf("synced clans len = %d, want 1", len(whitelist.SyncedClans))
	}
	if whitelist.SyncedClans[0].DiscordRoleID != "role-1" {
		t.Fatalf("discord_role_id = %q, want role-1", whitelist.SyncedClans[0].DiscordRoleID)
	}

	if err = store.RemoveWhitelistEntry(context.Background(), "group-1"); err != nil {
		t.Fatalf("RemoveWhitelistEntry() error = %v", err)
	}

	whitelist, err = store.LoadWhitelist(context.Background())
	if err != nil {
		t.Fatalf("LoadWhitelist() error = %v", err)
	}
	if len(whitelist.SyncedClans) != 0 {
		t.Fatalf("synced clans len = %d, want 0", len(whitelist.SyncedClans))
	}
}

func TestCloudSaveStore_AddWhitelistEntry_RetriesOnVersionGuardMismatch(t *testing.T) {
	svc := &fakeGameRecordService{}
	clobbered := false
	svc.onPost = func(input *admin_game_record.AdminPostGameRecordHandlerV1Params, f *fakeGameRecordService) {
		if input.Key != WhitelistRecordKey || clobbered {
			return
		}
		clobbered = true
		f.records[WhitelistRecordKey] = &whitelistRecord{
			Version:     recordVersion,
			Revision:    0,
			SyncedClans: []SyncedClan{},
		}
	}

	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}

	if err = store.AddWhitelistEntry(context.Background(), SyncedClan{
		ABGroupID:     "group-1",
		DiscordRoleID: "role-1",
	}); err != nil {
		t.Fatalf("AddWhitelistEntry() error = %v", err)
	}
	if svc.postCalls < 2 {
		t.Fatalf("postCalls = %d, want at least 2 due to retry", svc.postCalls)
	}
}

func TestCloudSaveStore_AddWhitelistEntry_FailsAfterMaxRetries(t *testing.T) {
	svc := &fakeGameRecordService{}
	svc.onPost = func(input *admin_game_record.AdminPostGameRecordHandlerV1Params, f *fakeGameRecordService) {
		if input.Key != WhitelistRecordKey {
			return
		}
		f.records[WhitelistRecordKey] = &whitelistRecord{
			Version:     recordVersion,
			Revision:    0,
			SyncedClans: []SyncedClan{},
		}
	}

	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}

	err = store.AddWhitelistEntry(context.Background(), SyncedClan{
		ABGroupID:     "group-1",
		DiscordRoleID: "role-1",
	})
	if err == nil {
		t.Fatal("AddWhitelistEntry() expected error, got nil")
	}
}
