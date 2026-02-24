package clan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"extend-discord/pkg/config"

	groupclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group"
	groupmemberclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group_member"
	"github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclientmodels"
)

const (
	discordRoleHardLimit = 250
	defaultMaxSynced     = 50
)

var (
	ErrUserNotInClan        = errors.New("user is not in a clan")
	ErrAlreadyInClan        = errors.New("user is already in a clan")
	ErrClanNameTaken        = errors.New("clan name is already taken")
	ErrNotLeaderOrAdmin     = errors.New("only clan leaders and admins can invite")
	ErrInviteeAlreadyInClan = errors.New("invitee is already in a clan")
	ErrInviteAlreadyExists  = errors.New("clan invite already exists")
	ErrNoPendingInvite      = errors.New("no pending clan invite")
	ErrSyncAlreadyActive    = errors.New("clan discord sync is already active")
	ErrRequestAlreadyOpen   = errors.New("clan already has a pending sync request")
	ErrNoPendingRequest     = errors.New("no pending sync request for clan")
	ErrClanNotFound         = errors.New("clan not found")
	ErrSyncNotActive        = errors.New("clan discord sync is not active")
	ErrRoleBudgetFull       = errors.New("Role budget full. Increase MAX_DISCORD_SYNCED_CLANS or revoke sync from another clan first.")
)

type GroupGateway interface {
	GetGroupByID(ctx context.Context, groupID string) (*groupclientmodels.ModelsGroupResponseV1, error)
	FindGroupByName(ctx context.Context, groupName string) (*groupclientmodels.ModelsGroupResponseV1, error)
	ListGroupMemberUserIDs(ctx context.Context, groupID string) ([]string, error)
	CreateGroup(ctx context.Context, accessToken, groupName string) (*groupclientmodels.ModelsGroupResponseV1, error)
	GetUserGroupInfo(ctx context.Context, accessToken, userID string) (*groupclientmodels.ModelsGetUserGroupInformationResponseV1, error)
	InviteToGroup(ctx context.Context, accessToken, inviteeUserID string) (*groupclientmodels.ModelsUserInvitationResponseV1, error)
	AcceptGroupInvitation(ctx context.Context, accessToken, groupID string) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error)
	RejectGroupInvitation(ctx context.Context, accessToken, groupID string) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error)
}

type IAMGateway interface {
	GetUserDiscordID(ctx context.Context, userID string) (string, error)
}

// DiscordMessenger provides only the methods used for channel/DM notifications.
type DiscordMessenger interface {
	CreateDMChannel(ctx context.Context, userID string) (string, error)
	SendMessage(ctx context.Context, channelID string, content string) error
}

type RoleGateway interface {
	CreateGuildRole(ctx context.Context, guildID, roleName string) (string, error)
	DeleteGuildRole(ctx context.Context, guildID, roleID string) error
	AddMemberRole(ctx context.Context, guildID, userID, roleID string) error
	RemoveMemberRole(ctx context.Context, guildID, userID, roleID string) error
}

type RequestResult struct {
	GroupID        string
	GroupName      string
	AdminNotified  bool
	AdminChannelID string
}

type ApproveResult struct {
	GroupID        string
	GroupName      string
	RoleID         string
	AssignedMember int
}

type RevokeResult struct {
	GroupID string
	RoleID  string
}

type CreateResult struct {
	GroupID   string
	GroupName string
}

type InviteResult struct {
	GroupID string
}

type AcceptInviteResult struct {
	GroupID       string
	GroupName     string
	RoleAssigned  bool
	DiscordRoleID string
}

type Service struct {
	store        *CloudSaveStore
	cache        *WhitelistCache
	group        GroupGateway
	iam          IAMGateway
	role         RoleGateway
	messenger    DiscordMessenger
	configGetter func() *config.ClanCloudSaveConfig
	guildID      string
	logger       *slog.Logger
	now          func() time.Time
}

func NewService(
	store *CloudSaveStore,
	cache *WhitelistCache,
	group GroupGateway,
	iam IAMGateway,
	role RoleGateway,
	messenger DiscordMessenger,
	configGetter func() *config.ClanCloudSaveConfig,
	guildID string,
	logger *slog.Logger,
) *Service {
	if cache == nil && store != nil {
		cache = NewWhitelistCache(store)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		store:        store,
		cache:        cache,
		group:        group,
		iam:          iam,
		role:         role,
		messenger:    messenger,
		configGetter: configGetter,
		guildID:      strings.TrimSpace(guildID),
		logger:       logger,
		now:          time.Now,
	}
}

func (s *Service) LoadCache(ctx context.Context) error {
	if s.cache == nil {
		return fmt.Errorf("whitelist cache is not configured")
	}
	return s.cache.Load(ctx)
}

func (s *Service) StartCacheRefreshLoop(ctx context.Context, interval time.Duration) {
	if s.cache == nil {
		return
	}
	s.cache.StartRefreshLoop(ctx, interval, s.logger)
}

func (s *Service) CreateClan(
	ctx context.Context,
	requesterABUserID string,
	accessToken string,
	clanName string,
) (*CreateResult, error) {
	if s.group == nil {
		return nil, fmt.Errorf("clan service is not fully configured")
	}

	requesterABUserID = strings.TrimSpace(requesterABUserID)
	clanName = strings.TrimSpace(clanName)
	if requesterABUserID == "" || clanName == "" {
		return nil, fmt.Errorf("requester user ID and clan name are required")
	}

	info, err := s.group.GetUserGroupInfo(ctx, accessToken, requesterABUserID)
	if err != nil && !isGroupMembershipNotFound(err) {
		return nil, err
	}
	if info != nil && strings.EqualFold(strings.TrimSpace(info.Status), "JOINED") {
		return nil, ErrAlreadyInClan
	}

	existingGroup, err := s.group.FindGroupByName(ctx, clanName)
	if err != nil {
		return nil, err
	}
	if existingGroup != nil && existingGroup.GroupID != nil && strings.TrimSpace(*existingGroup.GroupID) != "" {
		return nil, ErrClanNameTaken
	}

	created, err := s.group.CreateGroup(ctx, accessToken, clanName)
	if err != nil {
		if mapped := mapCreateClanError(err); mapped != nil {
			return nil, mapped
		}
		return nil, err
	}
	if created == nil || created.GroupID == nil {
		return nil, fmt.Errorf("group creation returned empty response")
	}

	groupID := strings.TrimSpace(*created.GroupID)
	groupName := clanName
	if created.GroupName != nil && strings.TrimSpace(*created.GroupName) != "" {
		groupName = strings.TrimSpace(*created.GroupName)
	}
	return &CreateResult{
		GroupID:   groupID,
		GroupName: groupName,
	}, nil
}

func (s *Service) InviteMember(
	ctx context.Context,
	inviterABUserID string,
	inviterAccessToken string,
	inviteeABUserID string,
) (*InviteResult, error) {
	if s.group == nil {
		return nil, fmt.Errorf("clan service is not fully configured")
	}

	inviterABUserID = strings.TrimSpace(inviterABUserID)
	inviteeABUserID = strings.TrimSpace(inviteeABUserID)
	if inviterABUserID == "" || inviteeABUserID == "" {
		return nil, fmt.Errorf("inviter and invitee IDs are required")
	}

	result, err := s.group.InviteToGroup(ctx, inviterAccessToken, inviteeABUserID)
	if err != nil {
		if mapped := mapInviteError(err); mapped != nil {
			return nil, mapped
		}
		return nil, err
	}
	groupID := ""
	if result != nil && result.GroupID != nil {
		groupID = strings.TrimSpace(*result.GroupID)
	}
	return &InviteResult{GroupID: groupID}, nil
}

func (s *Service) AcceptInvite(
	ctx context.Context,
	userABUserID string,
	userDiscordID string,
	userAccessToken string,
) (*AcceptInviteResult, error) {
	if s.group == nil {
		return nil, fmt.Errorf("clan service is not fully configured")
	}

	userABUserID = strings.TrimSpace(userABUserID)
	if userABUserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	info, err := s.group.GetUserGroupInfo(ctx, userAccessToken, userABUserID)
	if err != nil {
		if isGroupMembershipNotFound(err) {
			return nil, ErrNoPendingInvite
		}
		return nil, err
	}
	if info == nil || info.GroupID == nil || strings.TrimSpace(*info.GroupID) == "" {
		return nil, ErrNoPendingInvite
	}

	status := strings.ToUpper(strings.TrimSpace(info.Status))
	switch status {
	case "JOINED":
		return nil, ErrAlreadyInClan
	case "INVITE":
		// Continue.
	default:
		return nil, ErrNoPendingInvite
	}

	groupID := strings.TrimSpace(*info.GroupID)
	if _, err = s.group.AcceptGroupInvitation(ctx, userAccessToken, groupID); err != nil {
		if mapped := mapInviteActionError(err); mapped != nil {
			return nil, mapped
		}
		return nil, err
	}

	groupName := groupID
	if groupInfo, groupErr := s.group.GetGroupByID(ctx, groupID); groupErr == nil && groupInfo != nil {
		if groupInfo.GroupName != nil && strings.TrimSpace(*groupInfo.GroupName) != "" {
			groupName = strings.TrimSpace(*groupInfo.GroupName)
		}
	}

	roleAssigned := false
	discordRoleID := ""
	if s.cache != nil && s.role != nil && strings.TrimSpace(s.guildID) != "" {
		if entry, ok := s.cache.Get(groupID); ok && strings.TrimSpace(entry.DiscordRoleID) != "" {
			targetDiscordID := strings.TrimSpace(userDiscordID)
			if targetDiscordID == "" && s.iam != nil {
				if resolvedDiscordID, resolvedErr := s.iam.GetUserDiscordID(ctx, userABUserID); resolvedErr == nil {
					targetDiscordID = strings.TrimSpace(resolvedDiscordID)
				}
			}

			if targetDiscordID != "" {
				if addErr := s.role.AddMemberRole(ctx, s.guildID, targetDiscordID, entry.DiscordRoleID); addErr != nil {
					s.logger.Warn("failed to assign synced clan role to accepted member",
						"error", addErr,
						"group_id", groupID,
						"discord_user_id", targetDiscordID,
					)
				} else {
					roleAssigned = true
					discordRoleID = entry.DiscordRoleID
				}
			}
		}
	}

	return &AcceptInviteResult{
		GroupID:       groupID,
		GroupName:     groupName,
		RoleAssigned:  roleAssigned,
		DiscordRoleID: discordRoleID,
	}, nil
}

func (s *Service) DeclineInvite(
	ctx context.Context,
	userABUserID string,
	userAccessToken string,
) error {
	if s.group == nil {
		return fmt.Errorf("clan service is not fully configured")
	}

	userABUserID = strings.TrimSpace(userABUserID)
	if userABUserID == "" {
		return fmt.Errorf("user ID is required")
	}

	info, err := s.group.GetUserGroupInfo(ctx, userAccessToken, userABUserID)
	if err != nil {
		if isGroupMembershipNotFound(err) {
			return ErrNoPendingInvite
		}
		return err
	}
	if info == nil || info.GroupID == nil || strings.TrimSpace(*info.GroupID) == "" {
		return ErrNoPendingInvite
	}
	if !strings.EqualFold(strings.TrimSpace(info.Status), "INVITE") {
		return ErrNoPendingInvite
	}

	if _, err = s.group.RejectGroupInvitation(ctx, userAccessToken, strings.TrimSpace(*info.GroupID)); err != nil {
		if mapped := mapInviteActionError(err); mapped != nil {
			return mapped
		}
		return err
	}
	return nil
}

func (s *Service) RequestSync(
	ctx context.Context,
	requesterABUserID, requesterDiscordUserID, requesterAccessToken string,
) (*RequestResult, error) {
	if s.store == nil || s.cache == nil || s.group == nil {
		return nil, fmt.Errorf("clan sync service is not fully configured")
	}

	groupID, groupName, err := s.resolveRequesterClan(ctx, requesterABUserID, requesterAccessToken)
	if err != nil {
		return nil, err
	}

	if _, ok := s.cache.Get(groupID); ok {
		return nil, ErrSyncAlreadyActive
	}

	existingReq, err := s.store.GetSyncRequest(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if existingReq != nil && existingReq.Status == SyncRequestStatusPending {
		return nil, ErrRequestAlreadyOpen
	}

	req := &SyncRequest{
		ABGroupID:                groupID,
		RequestedByABUserID:      strings.TrimSpace(requesterABUserID),
		RequestedByDiscordUserID: strings.TrimSpace(requesterDiscordUserID),
		Status:                   SyncRequestStatusPending,
		CreatedAt:                s.now().UTC().Format(time.RFC3339),
	}
	if err = s.store.UpsertSyncRequest(ctx, req); err != nil {
		return nil, err
	}

	cfg := s.safeConfig()
	adminNotified := false
	adminChannelID := normalizeDiscordChannelID(cfg.AdminNotificationChannelID)
	if adminChannelID != "" && s.messenger != nil {
		msg := fmt.Sprintf(
			"Clan Discord sync request pending: %s (`%s`) requested by <@%s>.",
			groupName, groupID, requesterDiscordUserID,
		)
		if notifyErr := s.messenger.SendMessage(ctx, adminChannelID, msg); notifyErr != nil {
			s.logger.Warn(
				"failed to send clan sync request notification",
				"error", notifyErr,
				"group_id", groupID,
				"admin_channel_id", adminChannelID,
			)
		} else {
			adminNotified = true
		}
	}

	return &RequestResult{
		GroupID:        groupID,
		GroupName:      groupName,
		AdminNotified:  adminNotified,
		AdminChannelID: adminChannelID,
	}, nil
}

func (s *Service) ApproveSync(ctx context.Context, clanNameOrID string) (*ApproveResult, error) {
	if s.store == nil || s.cache == nil || s.group == nil || s.iam == nil || s.role == nil {
		return nil, fmt.Errorf("clan sync service is not fully configured")
	}

	groupID, groupName, err := s.resolveClan(ctx, clanNameOrID)
	if err != nil {
		return nil, err
	}
	if _, ok := s.cache.Get(groupID); ok {
		return nil, ErrSyncAlreadyActive
	}

	req, err := s.store.GetSyncRequest(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Status != SyncRequestStatusPending {
		return nil, ErrNoPendingRequest
	}

	if s.availableSlots() <= 0 {
		return nil, ErrRoleBudgetFull
	}

	roleID, err := s.role.CreateGuildRole(ctx, s.guildID, clanRoleName(groupName))
	if err != nil {
		return nil, err
	}

	memberIDs, err := s.group.ListGroupMemberUserIDs(ctx, groupID)
	if err != nil {
		_ = s.role.DeleteGuildRole(ctx, s.guildID, roleID)
		return nil, err
	}

	assigned := 0
	for _, memberID := range memberIDs {
		discordID, discordErr := s.iam.GetUserDiscordID(ctx, memberID)
		if discordErr != nil || strings.TrimSpace(discordID) == "" {
			continue
		}
		if addErr := s.role.AddMemberRole(ctx, s.guildID, discordID, roleID); addErr == nil {
			assigned++
		}
	}

	entry := SyncedClan{
		ABGroupID:       groupID,
		DiscordRoleID:   roleID,
		GroupNameCached: groupName,
		ApprovedAt:      s.now().UTC().Format(time.RFC3339),
	}
	if err = s.store.AddWhitelistEntry(ctx, entry); err != nil {
		_ = s.role.DeleteGuildRole(ctx, s.guildID, roleID)
		return nil, err
	}
	s.cache.Upsert(entry)

	req.Status = SyncRequestStatusApproved
	req.RejectReason = ""
	if err = s.store.UpsertSyncRequest(ctx, req); err != nil {
		s.logger.Warn("failed to mark sync request approved", "error", err, "group_id", groupID)
	}

	return &ApproveResult{
		GroupID:        groupID,
		GroupName:      groupName,
		RoleID:         roleID,
		AssignedMember: assigned,
	}, nil
}

func (s *Service) RejectSync(ctx context.Context, clanNameOrID, reason string) error {
	if s.store == nil || s.group == nil {
		return fmt.Errorf("clan sync service is not fully configured")
	}

	groupID, groupName, err := s.resolveClan(ctx, clanNameOrID)
	if err != nil {
		return err
	}

	req, err := s.store.GetSyncRequest(ctx, groupID)
	if err != nil {
		return err
	}
	if req == nil || req.Status != SyncRequestStatusPending {
		return ErrNoPendingRequest
	}

	req.Status = SyncRequestStatusRejected
	req.RejectReason = strings.TrimSpace(reason)
	if err = s.store.UpsertSyncRequest(ctx, req); err != nil {
		return err
	}

	if req.RejectReason != "" && strings.TrimSpace(req.RequestedByDiscordUserID) != "" && s.messenger != nil {
		dmChannelID, dmErr := s.messenger.CreateDMChannel(ctx, req.RequestedByDiscordUserID)
		if dmErr == nil {
			message := fmt.Sprintf(
				"Your clan Discord sync request for %s was rejected. Reason: %s",
				groupName, req.RejectReason,
			)
			if sendErr := s.messenger.SendMessage(ctx, dmChannelID, message); sendErr != nil {
				s.logger.Warn("failed to DM clan sync rejection", "error", sendErr, "group_id", groupID)
			}
		}
	}

	return nil
}

func (s *Service) RevokeSync(ctx context.Context, clanNameOrID string) (*RevokeResult, error) {
	if s.store == nil || s.cache == nil || s.group == nil || s.iam == nil || s.role == nil {
		return nil, fmt.Errorf("clan sync service is not fully configured")
	}

	entry, err := s.resolveSyncedClan(ctx, clanNameOrID)
	if err != nil {
		return nil, err
	}

	memberIDs, err := s.group.ListGroupMemberUserIDs(ctx, entry.ABGroupID)
	if err != nil {
		return nil, err
	}
	for _, memberID := range memberIDs {
		discordID, discordErr := s.iam.GetUserDiscordID(ctx, memberID)
		if discordErr != nil || strings.TrimSpace(discordID) == "" {
			continue
		}
		_ = s.role.RemoveMemberRole(ctx, s.guildID, discordID, entry.DiscordRoleID)
	}

	if err = s.role.DeleteGuildRole(ctx, s.guildID, entry.DiscordRoleID); err != nil {
		return nil, err
	}
	if err = s.store.RemoveWhitelistEntry(ctx, entry.ABGroupID); err != nil {
		return nil, err
	}
	s.cache.Remove(entry.ABGroupID)

	return &RevokeResult{
		GroupID: entry.ABGroupID,
		RoleID:  entry.DiscordRoleID,
	}, nil
}

func (s *Service) availableSlots() int {
	if s.cache == nil {
		return 0
	}

	cfg := s.safeConfig()
	maxSynced := cfg.MaxDiscordSyncedClans
	if maxSynced > discordRoleHardLimit {
		maxSynced = discordRoleHardLimit
	}
	return maxSynced - s.cache.Count()
}

func (s *Service) safeConfig() *config.ClanCloudSaveConfig {
	if s.configGetter == nil {
		return &config.ClanCloudSaveConfig{
			MaxDiscordSyncedClans: defaultMaxSynced,
		}
	}
	cfg := s.configGetter()
	if cfg == nil {
		return &config.ClanCloudSaveConfig{
			MaxDiscordSyncedClans: defaultMaxSynced,
		}
	}

	maxSynced := cfg.MaxDiscordSyncedClans
	if maxSynced <= 0 {
		maxSynced = defaultMaxSynced
	}
	return &config.ClanCloudSaveConfig{
		MaxDiscordSyncedClans:      maxSynced,
		AdminNotificationChannelID: normalizeDiscordChannelID(cfg.AdminNotificationChannelID),
	}
}

func normalizeDiscordChannelID(raw string) string {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(value, "<#") && strings.HasSuffix(value, ">") && len(value) > 3 {
		value = value[2 : len(value)-1]
	}
	return strings.TrimSpace(value)
}

func (s *Service) resolveRequesterClan(
	ctx context.Context,
	requesterABUserID string,
	requesterAccessToken string,
) (string, string, error) {
	requesterABUserID = strings.TrimSpace(requesterABUserID)
	requesterAccessToken = strings.TrimSpace(requesterAccessToken)
	if requesterABUserID == "" || requesterAccessToken == "" {
		return "", "", ErrUserNotInClan
	}

	info, err := s.group.GetUserGroupInfo(ctx, requesterAccessToken, requesterABUserID)
	if err != nil {
		if isGroupMembershipNotFound(err) {
			return "", "", ErrUserNotInClan
		}
		return "", "", err
	}
	if info == nil || info.GroupID == nil {
		return "", "", ErrUserNotInClan
	}
	groupID := strings.TrimSpace(*info.GroupID)
	status := strings.ToUpper(strings.TrimSpace(info.Status))
	if groupID == "" {
		return "", "", ErrUserNotInClan
	}
	if status == "INVITE" || status == "REQUESTED" {
		return "", "", ErrUserNotInClan
	}

	group, err := s.group.GetGroupByID(ctx, groupID)
	if err != nil {
		return "", "", err
	}
	groupName := groupID
	if group != nil && group.GroupName != nil && strings.TrimSpace(*group.GroupName) != "" {
		groupName = strings.TrimSpace(*group.GroupName)
	}
	return groupID, groupName, nil
}

func (s *Service) resolveClan(ctx context.Context, clanNameOrID string) (string, string, error) {
	ref := strings.TrimSpace(clanNameOrID)
	if ref == "" {
		return "", "", ErrClanNotFound
	}

	group, err := s.group.GetGroupByID(ctx, ref)
	if err == nil && group != nil && group.GroupID != nil {
		groupName := ref
		if group.GroupName != nil && strings.TrimSpace(*group.GroupName) != "" {
			groupName = strings.TrimSpace(*group.GroupName)
		}
		return strings.TrimSpace(*group.GroupID), groupName, nil
	}

	group, err = s.group.FindGroupByName(ctx, ref)
	if err != nil {
		return "", "", err
	}
	if group == nil || group.GroupID == nil {
		return "", "", ErrClanNotFound
	}

	groupID := strings.TrimSpace(*group.GroupID)
	groupName := ref
	if group.GroupName != nil && strings.TrimSpace(*group.GroupName) != "" {
		groupName = strings.TrimSpace(*group.GroupName)
	}
	return groupID, groupName, nil
}

func (s *Service) resolveSyncedClan(ctx context.Context, clanNameOrID string) (SyncedClan, error) {
	ref := strings.TrimSpace(clanNameOrID)
	if ref == "" {
		return SyncedClan{}, ErrSyncNotActive
	}

	if entry, ok := s.cache.Get(ref); ok {
		return entry, nil
	}
	for _, entry := range s.cache.Snapshot() {
		if strings.EqualFold(strings.TrimSpace(entry.GroupNameCached), ref) {
			return entry, nil
		}
	}

	groupID, _, err := s.resolveClan(ctx, ref)
	if err != nil {
		return SyncedClan{}, err
	}
	entry, ok := s.cache.Get(groupID)
	if !ok {
		return SyncedClan{}, ErrSyncNotActive
	}
	return entry, nil
}

func isGroupMembershipNotFound(err error) bool {
	if err == nil {
		return false
	}

	var (
		v1NotFound *groupmemberclient.GetUserGroupInformationPublicV1NotFound
		v2NotFound *groupmemberclient.GetUserGroupInformationPublicV2NotFound
	)
	return errors.As(err, &v1NotFound) || errors.As(err, &v2NotFound)
}

type errorPayloadCarrier interface {
	GetPayload() *groupclientmodels.ResponseErrorResponse
}

func errorCodeFrom(err error) int32 {
	var carrier errorPayloadCarrier
	if !errors.As(err, &carrier) || carrier.GetPayload() == nil || carrier.GetPayload().ErrorCode == nil {
		return 0
	}
	return *carrier.GetPayload().ErrorCode
}

func mapCreateClanError(err error) error {
	if err == nil {
		return nil
	}

	code := errorCodeFrom(err)
	switch code {
	case 73342:
		return ErrAlreadyInClan
	case 73346:
		return ErrClanNameTaken
	}

	var conflict *groupclient.CreateNewGroupPublicV1Conflict
	if errors.As(err, &conflict) && strings.Contains(strings.ToLower(strings.TrimSpace(conflict.Error())), "name") {
		return ErrClanNameTaken
	}
	return nil
}

func mapInviteError(err error) error {
	if err == nil {
		return nil
	}

	code := errorCodeFrom(err)
	switch code {
	case 73036:
		return ErrNotLeaderOrAdmin
	case 73437:
		return ErrInviteAlreadyExists
	case 73442:
		return ErrInviteeAlreadyInClan
	}

	var (
		forbidden *groupmemberclient.InviteGroupPublicV1Forbidden
		notFound  *groupmemberclient.InviteGroupPublicV1NotFound
	)
	if errors.As(err, &forbidden) || errors.As(err, &notFound) {
		return ErrNotLeaderOrAdmin
	}
	return nil
}

func mapInviteActionError(err error) error {
	if err == nil {
		return nil
	}

	code := errorCodeFrom(err)
	switch code {
	case 73443:
		return ErrNoPendingInvite
	case 73442:
		return ErrAlreadyInClan
	}

	var (
		acceptNotFound *groupmemberclient.AcceptGroupInvitationPublicV1NotFound
		rejectNotFound *groupmemberclient.RejectGroupInvitationPublicV1NotFound
		acceptConflict *groupmemberclient.AcceptGroupInvitationPublicV1Conflict
		rejectConflict *groupmemberclient.RejectGroupInvitationPublicV1Conflict
	)
	if errors.As(err, &acceptNotFound) || errors.As(err, &rejectNotFound) {
		return ErrNoPendingInvite
	}
	if errors.As(err, &acceptConflict) || errors.As(err, &rejectConflict) {
		return ErrAlreadyInClan
	}
	return nil
}

func clanRoleName(groupName string) string {
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		groupName = "Clan"
	}
	return "Clan · " + groupName
}
