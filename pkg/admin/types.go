// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package admin

// AuthCheckResponse is the response for the auth check endpoint.
type AuthCheckResponse struct {
	Authenticated bool   `json:"authenticated"`
	Reason        string `json:"reason,omitempty"`
	Message       string `json:"message,omitempty"`
	LoginURL      string `json:"loginUrl,omitempty"`
	User          *User  `json:"user,omitempty"`
}

// User contains basic user information for the admin.
type User struct {
	UserID       string `json:"userId"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
}

// AuthReason constants for auth check response.
const (
	ReasonNotLoggedIn  = "not_logged_in"
	ReasonNoPermission = "no_permission"
)

// ConfigResponse is the response for GET /config.
type ConfigResponse struct {
	Namespace string `json:"namespace"`
	GuildID   string `json:"guildId"`
}

// RoleMappingsResponse is the response for GET /role-mappings.
type RoleMappingsResponse struct {
	Mappings []RoleMapping `json:"mappings"`
	Total    int           `json:"total"`
}

// RoleMapping is the API representation of an entitlement-to-role mapping.
type RoleMapping struct {
	EntitlementSKU string   `json:"entitlementSku"`
	DiscordRoles   []string `json:"discordRoles"`
	Enabled        bool     `json:"enabled"`
}

// CreateRoleMappingRequest is the request for POST /role-mappings.
type CreateRoleMappingRequest struct {
	EntitlementSKU string   `json:"entitlementSku"`
	DiscordRoles   []string `json:"discordRoles"`
	Enabled        bool     `json:"enabled"`
}

// UpdateRoleMappingRequest is the request for PUT /role-mappings/:sku.
type UpdateRoleMappingRequest struct {
	DiscordRoles []string `json:"discordRoles,omitempty"`
	Enabled      *bool    `json:"enabled,omitempty"`
}

// DiscordRolesResponse is the response for GET /discord/roles.
type DiscordRolesResponse struct {
	Roles []DiscordRole `json:"roles"`
}

// DiscordRole is the API representation of a Discord role.
type DiscordRole struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    int    `json:"color"`
	Position int    `json:"position"`
}

// DiscordRoleAliasesResponse is the response for GET /discord-role-aliases.
type DiscordRoleAliasesResponse struct {
	Roles map[string]string `json:"roles"` // name -> roleID
}

// UpdateDiscordRoleAliasesRequest is the request for PUT /discord-role-aliases.
type UpdateDiscordRoleAliasesRequest struct {
	Roles map[string]string `json:"roles"` // name -> roleID
}

// LeaderboardPostConfigResponse is the response for GET /leaderboard-post.
type LeaderboardPostConfigResponse struct {
	LeaderboardID string `json:"leaderboardId"`
	CycleID       string `json:"cycleId,omitempty"`
	ChannelID     string `json:"channelId"`
	TopN          int    `json:"topN"`
	EmbedTitle    string `json:"embedTitle,omitempty"`
	EmbedColor    int    `json:"embedColor,omitempty"`
	EntryFormat   string `json:"entryFormat,omitempty"`
	MentionLinked bool   `json:"mentionLinked,omitempty"`
	HeaderText    string `json:"headerText,omitempty"`
	FooterText    string `json:"footerText,omitempty"`
	UseCodeBlock  bool   `json:"useCodeBlock,omitempty"`
}

// UpdateLeaderboardPostConfigRequest is the request for PUT /leaderboard-post.
type UpdateLeaderboardPostConfigRequest struct {
	LeaderboardID string `json:"leaderboardId"`
	CycleID       string `json:"cycleId,omitempty"`
	ChannelID     string `json:"channelId"`
	TopN          int    `json:"topN"`
	EmbedTitle    string `json:"embedTitle,omitempty"`
	EmbedColor    int    `json:"embedColor,omitempty"`
	EntryFormat   string `json:"entryFormat,omitempty"`
	MentionLinked bool   `json:"mentionLinked,omitempty"`
	HeaderText    string `json:"headerText,omitempty"`
	FooterText    string `json:"footerText,omitempty"`
	UseCodeBlock  bool   `json:"useCodeBlock,omitempty"`
}

// RankConfigResponse is the response for GET /rank.
type RankConfigResponse struct {
	OnlyAllowMe   bool     `json:"onlyAllowMe"`
	LeaderboardID string   `json:"leaderboardId"`
	StatisticKeys []string `json:"statisticKeys"`
	BotMessage    string   `json:"botMessage"`
}

// UpdateRankConfigRequest is the request for PUT /rank.
type UpdateRankConfigRequest struct {
	OnlyAllowMe   bool     `json:"onlyAllowMe"`
	LeaderboardID string   `json:"leaderboardId"`
	StatisticKeys []string `json:"statisticKeys"`
	BotMessage    string   `json:"botMessage"`
}

// MatchConfigResponse is the response for GET /match.
type MatchConfigResponse struct {
	PartyConfigurationName  string `json:"partyConfigurationName"`
	VersusConfigurationName string `json:"versusConfigurationName"`
}

// UpdateMatchConfigRequest is the request for PUT /match.
type UpdateMatchConfigRequest struct {
	PartyConfigurationName  string `json:"partyConfigurationName"`
	VersusConfigurationName string `json:"versusConfigurationName"`
}

// PartyConfigResponse is the response for GET /party.
type PartyConfigResponse struct {
	Enabled                bool   `json:"enabled"`
	SessionTemplateName    string `json:"sessionTemplateName"`
	VoiceChannelCategory   string `json:"voiceChannelCategory"`
	CleanupIntervalSeconds int    `json:"cleanupIntervalSeconds"`
}

// UpdatePartyConfigRequest is the request for PUT /party.
type UpdatePartyConfigRequest struct {
	Enabled                bool   `json:"enabled"`
	SessionTemplateName    string `json:"sessionTemplateName"`
	VoiceChannelCategory   string `json:"voiceChannelCategory"`
	CleanupIntervalSeconds int    `json:"cleanupIntervalSeconds"`
}

// GameLaunchConfigResponse is the response for GET /game-launch.
type GameLaunchConfigResponse struct {
	LaunchCommands map[string]string `json:"launchCommands"`
	Enabled        bool              `json:"enabled"`
}

// UpdateGameLaunchConfigRequest is the request for PUT /game-launch.
type UpdateGameLaunchConfigRequest struct {
	LaunchCommands map[string]string `json:"launchCommands"`
	Enabled        bool              `json:"enabled"`
}

// StatisticsRoleMapping is the API representation of a statistics-to-role mapping.
type StatisticsRoleMapping struct {
	ID           string   `json:"id"`
	StatCode     string   `json:"statCode"`
	Operator     string   `json:"operator"`
	Threshold    float64  `json:"threshold"`
	DiscordRoles []string `json:"discordRoles"`
	Enabled      bool     `json:"enabled"`
}

// StatisticsRoleMappingsResponse is the response for GET /statistics-role-mappings.
type StatisticsRoleMappingsResponse struct {
	Mappings []StatisticsRoleMapping `json:"mappings"`
	Total    int                     `json:"total"`
}

// CreateStatisticsRoleMappingRequest is the request for POST /statistics-role-mappings.
type CreateStatisticsRoleMappingRequest struct {
	StatCode     string   `json:"statCode"`
	Operator     string   `json:"operator"`
	Threshold    float64  `json:"threshold"`
	DiscordRoles []string `json:"discordRoles"`
	Enabled      bool     `json:"enabled"`
}

// UpdateStatisticsRoleMappingRequest is the request for PUT /statistics-role-mappings/:id.
type UpdateStatisticsRoleMappingRequest struct {
	StatCode     *string  `json:"statCode,omitempty"`
	Operator     *string  `json:"operator,omitempty"`
	Threshold    *float64 `json:"threshold,omitempty"`
	DiscordRoles []string `json:"discordRoles,omitempty"`
	Enabled      *bool    `json:"enabled,omitempty"`
}

// ClanSyncResponse is the response for GET /clan-sync.
type ClanSyncResponse struct {
	Requests        []ClanSyncRequestInfo `json:"requests"`
	Summary         ClanSyncSummary       `json:"summary"`
	MaxSyncedClans  int                   `json:"maxSyncedClans"`
	BudgetRemaining int                   `json:"budgetRemaining"`
}

// ClanSyncSummary contains counts by status.
type ClanSyncSummary struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
	Revoked  int `json:"revoked"`
}

// ClanSyncRequestInfo is the API representation of a clan sync request.
type ClanSyncRequestInfo struct {
	ABGroupID          string    `json:"abGroupId"`
	GroupName          string    `json:"groupName"`
	RequesterABUserID  string    `json:"requesterAbUserId"`
	RequesterDiscordID string    `json:"requesterDiscordId"`
	Status             string    `json:"status"`
	DiscordRoleID      string    `json:"discordRoleId,omitempty"`
	RejectReason       string    `json:"rejectReason,omitempty"`
	RequestedAt        string    `json:"requestedAt"`
	DecidedAt          string    `json:"decidedAt,omitempty"`
	DecidedBy          string    `json:"decidedBy,omitempty"`
	ClanInfo           *ClanInfo `json:"clanInfo,omitempty"`
}

// ClanInfo contains enriched clan data from AGS Group API.
type ClanInfo struct {
	MemberCount int    `json:"memberCount"`
	MaxMembers  int    `json:"maxMembers"`
	JoinType    string `json:"joinType"`
	LeaderCount int    `json:"leaderCount"`
}

// RejectClanSyncRequest is the request body for POST /clan-sync/{groupId}/reject.
type RejectClanSyncRequest struct {
	Reason string `json:"reason,omitempty"`
}

// UpdateClanSyncMaxRequest is the request body for PUT /clan-sync/config.
type UpdateClanSyncMaxRequest struct {
	MaxSyncedClans int `json:"maxSyncedClans"`
}
