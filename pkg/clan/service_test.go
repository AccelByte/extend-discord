package clan

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"extend-discord/pkg/config"

	"github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclientmodels"
)

type fakeGroupGateway struct {
	groups      map[string]*groupclientmodels.ModelsGroupResponseV1
	members     map[string][]string
	userInfo    map[string]*groupclientmodels.ModelsGetUserGroupInformationResponseV1
	createCalls int
}

func (f *fakeGroupGateway) GetGroupByID(_ context.Context, groupID string) (*groupclientmodels.ModelsGroupResponseV1, error) {
	return f.groups[groupID], nil
}

func (f *fakeGroupGateway) FindGroupByName(_ context.Context, groupName string) (*groupclientmodels.ModelsGroupResponseV1, error) {
	for _, g := range f.groups {
		if g == nil || g.GroupName == nil {
			continue
		}
		if *g.GroupName == groupName {
			return g, nil
		}
	}
	return nil, nil
}

func (f *fakeGroupGateway) ListGroupMemberUserIDs(_ context.Context, groupID string) ([]string, error) {
	return f.members[groupID], nil
}

func (f *fakeGroupGateway) CreateGroup(_ context.Context, _ string, groupName string) (*groupclientmodels.ModelsGroupResponseV1, error) {
	f.createCalls++
	groupID := "group-created"
	if f.groups != nil {
		if existing, ok := f.groups[groupID]; ok {
			return existing, nil
		}
	}
	return &groupclientmodels.ModelsGroupResponseV1{
		GroupID:   &groupID,
		GroupName: &groupName,
	}, nil
}

func (f *fakeGroupGateway) GetUserGroupInfo(_ context.Context, _, userID string) (*groupclientmodels.ModelsGetUserGroupInformationResponseV1, error) {
	if f.userInfo == nil {
		return nil, nil
	}
	return f.userInfo[userID], nil
}

func (f *fakeGroupGateway) InviteToGroup(_ context.Context, _, _ string) (*groupclientmodels.ModelsUserInvitationResponseV1, error) {
	groupID := "group-1"
	userID := "invitee"
	return &groupclientmodels.ModelsUserInvitationResponseV1{
		GroupID: &groupID,
		UserID:  &userID,
	}, nil
}

func (f *fakeGroupGateway) AcceptGroupInvitation(_ context.Context, _, groupID string) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error) {
	userID := "accepter"
	return &groupclientmodels.ModelsMemberRequestGroupResponseV1{
		GroupID: &groupID,
		UserID:  &userID,
	}, nil
}

func (f *fakeGroupGateway) RejectGroupInvitation(_ context.Context, _, groupID string) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error) {
	userID := "accepter"
	return &groupclientmodels.ModelsMemberRequestGroupResponseV1{
		GroupID: &groupID,
		UserID:  &userID,
	}, nil
}

type fakeIAMGateway struct {
	discordIDs map[string]string
}

func (f *fakeIAMGateway) GetUserDiscordID(_ context.Context, userID string) (string, error) {
	return f.discordIDs[userID], nil
}

type fakeRoleGateway struct {
	createdRoleID string
	addedRoles    []struct {
		guildID string
		userID  string
		roleID  string
	}
}

func (f *fakeRoleGateway) CreateGuildRole(_ context.Context, _, _ string) (string, error) {
	if f.createdRoleID == "" {
		f.createdRoleID = "role-1"
	}
	return f.createdRoleID, nil
}

func (f *fakeRoleGateway) DeleteGuildRole(_ context.Context, _, _ string) error { return nil }
func (f *fakeRoleGateway) AddMemberRole(_ context.Context, guildID, userID, roleID string) error {
	f.addedRoles = append(f.addedRoles, struct {
		guildID string
		userID  string
		roleID  string
	}{
		guildID: guildID,
		userID:  userID,
		roleID:  roleID,
	})
	return nil
}
func (f *fakeRoleGateway) RemoveMemberRole(_ context.Context, _, _, _ string) error {
	return nil
}

type fakeMessenger struct {
	channelID string
	content   string
}

func (f *fakeMessenger) CreateDMChannel(_ context.Context, userID string) (string, error) {
	return "dm-" + userID, nil
}

func (f *fakeMessenger) SendMessage(_ context.Context, channelID string, content string) error {
	f.channelID = channelID
	f.content = content
	return nil
}

func TestService_RequestSyncCreatesPendingRequest(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}
	cache := NewWhitelistCache(store)
	if err = cache.Load(context.Background()); err != nil {
		t.Fatalf("cache.Load() error = %v", err)
	}

	groupID := "group-1"
	groupName := "Alpha"
	group := &groupclientmodels.ModelsGroupResponseV1{
		GroupID:   &groupID,
		GroupName: &groupName,
	}
	groupGateway := &fakeGroupGateway{
		userInfo: map[string]*groupclientmodels.ModelsGetUserGroupInformationResponseV1{
			"ab-user-1": {
				GroupID: &groupID,
				Status:  "JOINED",
			},
		},
		groups: map[string]*groupclientmodels.ModelsGroupResponseV1{groupID: group},
	}
	messenger := &fakeMessenger{}

	service := NewService(
		store,
		cache,
		groupGateway,
		&fakeIAMGateway{},
		&fakeRoleGateway{},
		messenger,
		func() *config.ClanCloudSaveConfig {
			return &config.ClanCloudSaveConfig{
				MaxDiscordSyncedClans:      50,
				AdminNotificationChannelID: "admin-channel",
			}
		},
		"guild-1",
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
	)

	result, err := service.RequestSync(context.Background(), "ab-user-1", "discord-1", "user-token")
	if err != nil {
		t.Fatalf("RequestSync() error = %v", err)
	}
	if result.GroupID != groupID {
		t.Fatalf("group ID = %q, want %q", result.GroupID, groupID)
	}
	if result.GroupName != groupName {
		t.Fatalf("group name = %q, want %q", result.GroupName, groupName)
	}
	if !result.AdminNotified {
		t.Fatalf("admin notified = %v, want true", result.AdminNotified)
	}
	if result.AdminChannelID != "admin-channel" {
		t.Fatalf("admin channel = %q, want %q", result.AdminChannelID, "admin-channel")
	}

	req, err := store.GetSyncRequest(context.Background(), groupID)
	if err != nil {
		t.Fatalf("GetSyncRequest() error = %v", err)
	}
	if req == nil || req.Status != SyncRequestStatusPending {
		t.Fatalf("request status = %v, want pending", req)
	}
	if messenger.channelID != "admin-channel" {
		t.Fatalf("notified channel = %q, want %q", messenger.channelID, "admin-channel")
	}
}

func TestService_ApproveSyncFailsWhenRoleBudgetFull(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}
	cache := NewWhitelistCache(store)

	group1 := "group-1"
	group1Name := "Alpha"
	if err = store.AddWhitelistEntry(context.Background(), SyncedClan{
		ABGroupID:       group1,
		DiscordRoleID:   "role-1",
		GroupNameCached: group1Name,
	}); err != nil {
		t.Fatalf("AddWhitelistEntry(group-1) error = %v", err)
	}
	if err = cache.Load(context.Background()); err != nil {
		t.Fatalf("cache.Load() error = %v", err)
	}

	group2 := "group-2"
	group2Name := "Beta"
	if err = store.UpsertSyncRequest(context.Background(), &SyncRequest{
		ABGroupID:                group2,
		RequestedByABUserID:      "ab-user-2",
		RequestedByDiscordUserID: "discord-2",
		Status:                   SyncRequestStatusPending,
	}); err != nil {
		t.Fatalf("UpsertSyncRequest() error = %v", err)
	}

	groupGateway := &fakeGroupGateway{
		groups: map[string]*groupclientmodels.ModelsGroupResponseV1{
			group2: {
				GroupID:   &group2,
				GroupName: &group2Name,
			},
		},
	}
	service := NewService(
		store,
		cache,
		groupGateway,
		&fakeIAMGateway{},
		&fakeRoleGateway{},
		&fakeMessenger{},
		func() *config.ClanCloudSaveConfig {
			return &config.ClanCloudSaveConfig{
				MaxDiscordSyncedClans: 1,
			}
		},
		"guild-1",
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
	)

	_, err = service.ApproveSync(context.Background(), group2)
	if !errors.Is(err, ErrRoleBudgetFull) {
		t.Fatalf("ApproveSync() error = %v, want ErrRoleBudgetFull", err)
	}
}

func TestService_CreateClanRejectsWhenUserAlreadyJoined(t *testing.T) {
	groupID := "group-1"
	status := "JOINED"
	groupGateway := &fakeGroupGateway{
		userInfo: map[string]*groupclientmodels.ModelsGetUserGroupInformationResponseV1{
			"ab-user-1": {
				GroupID: &groupID,
				Status:  status,
			},
		},
	}

	service := NewService(
		nil,
		nil,
		groupGateway,
		nil,
		nil,
		nil,
		nil,
		"guild-1",
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
	)

	_, err := service.CreateClan(context.Background(), "ab-user-1", "user-token", "Alpha")
	if !errors.Is(err, ErrAlreadyInClan) {
		t.Fatalf("CreateClan() error = %v, want ErrAlreadyInClan", err)
	}
	if groupGateway.createCalls != 0 {
		t.Fatalf("CreateClan() create calls = %d, want 0", groupGateway.createCalls)
	}
}

func TestService_AcceptInviteAssignsSyncedRole(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}
	cache := NewWhitelistCache(store)

	groupID := "group-1"
	groupName := "Alpha"
	roleID := "role-1"
	if err = store.AddWhitelistEntry(context.Background(), SyncedClan{
		ABGroupID:       groupID,
		DiscordRoleID:   roleID,
		GroupNameCached: groupName,
	}); err != nil {
		t.Fatalf("AddWhitelistEntry() error = %v", err)
	}
	if err = cache.Load(context.Background()); err != nil {
		t.Fatalf("cache.Load() error = %v", err)
	}

	status := "INVITE"
	groupGateway := &fakeGroupGateway{
		userInfo: map[string]*groupclientmodels.ModelsGetUserGroupInformationResponseV1{
			"ab-user-1": {
				GroupID: &groupID,
				Status:  status,
			},
		},
		groups: map[string]*groupclientmodels.ModelsGroupResponseV1{
			groupID: {
				GroupID:   &groupID,
				GroupName: &groupName,
			},
		},
	}
	roleGateway := &fakeRoleGateway{}

	service := NewService(
		store,
		cache,
		groupGateway,
		&fakeIAMGateway{},
		roleGateway,
		nil,
		nil,
		"guild-1",
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
	)

	result, err := service.AcceptInvite(context.Background(), "ab-user-1", "discord-1", "user-token")
	if err != nil {
		t.Fatalf("AcceptInvite() error = %v", err)
	}
	if result == nil {
		t.Fatal("AcceptInvite() result is nil")
	}
	if !result.RoleAssigned {
		t.Fatalf("AcceptInvite() RoleAssigned = false, want true")
	}
	if result.DiscordRoleID != roleID {
		t.Fatalf("AcceptInvite() role ID = %q, want %q", result.DiscordRoleID, roleID)
	}
	if len(roleGateway.addedRoles) != 1 {
		t.Fatalf("AddMemberRole() calls = %d, want 1", len(roleGateway.addedRoles))
	}
	if roleGateway.addedRoles[0].guildID != "guild-1" {
		t.Fatalf("AddMemberRole() guild ID = %q, want guild-1", roleGateway.addedRoles[0].guildID)
	}
	if roleGateway.addedRoles[0].userID != "discord-1" {
		t.Fatalf("AddMemberRole() user ID = %q, want discord-1", roleGateway.addedRoles[0].userID)
	}
	if roleGateway.addedRoles[0].roleID != roleID {
		t.Fatalf("AddMemberRole() role ID = %q, want %q", roleGateway.addedRoles[0].roleID, roleID)
	}
}
