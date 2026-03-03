// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package config

import (
	"time"

	"extend-discord/pkg/rolesync"
)

const (
	GameRecordKey          = "extend-discord-config"
	ClanSyncRecordKey      = "extend-discord-clan-sync"
	ConfigVersion          = 1
	DefaultRefreshInterval = 5 * time.Minute
)

type CloudSaveConfig struct {
	Version         int                        `json:"version"`
	UpdatedAt       time.Time                  `json:"updatedAt"`
	RoleSync        RoleSyncCloudSaveConfig    `json:"roleSync"`
	Rank            *RankCloudSaveConfig       `json:"rank,omitempty"`
	LeaderboardPost *LeaderboardPostConfig     `json:"leaderboardPost,omitempty"`
	Match           *MatchCloudSaveConfig      `json:"match,omitempty"`
	GameLaunch      *GameLaunchCloudSaveConfig `json:"gameLaunch,omitempty"`
	Party *PartyCloudSaveConfig `json:"party,omitempty"`
	Meta  *RecordMeta           `json:"__META,omitempty"`
}

type RecordMeta struct {
	SetBy string `json:"set_by"`
}

const SetByServer = "SERVER"

type RoleSyncCloudSaveConfig struct {
	Mappings           []rolesync.EntitlementRoleMapping `json:"mappings"`
	DiscordRoles       map[string]string                 `json:"discordRoles,omitempty"`       // name -> roleID
	StatisticsMappings []rolesync.StatisticsRoleMapping  `json:"statisticsMappings,omitempty"` // statistics-based role mappings
}

// RankCloudSaveConfig contains configuration for the /rank command.
type RankCloudSaveConfig struct {
	OnlyAllowMe   bool     `json:"only_allow_me"`
	LeaderboardID string   `json:"leaderboard_id"`
	StatisticKeys []string `json:"statistic_keys"`
	BotMessage    string   `json:"bot_message"`
}

// LeaderboardPostConfig contains configuration for scheduled leaderboard posts.
type LeaderboardPostConfig struct {
	LeaderboardID string `json:"leaderboard_id"`
	CycleID       string `json:"cycle_id,omitempty"` // If set, fetch cycle rankings instead of all-time
	ChannelID     string `json:"channel_id"`
	TopN          int    `json:"top_n"`
	EmbedTitle    string `json:"embed_title,omitempty"`
	EmbedColor    int    `json:"embed_color,omitempty"`
	EntryFormat   string `json:"entry_format,omitempty"`   // Template: {rank}, {mention}, {name}, {score}
	MentionLinked bool   `json:"mention_linked,omitempty"` // If true, @mention Discord-linked users
	HeaderText    string `json:"header_text,omitempty"`    // Custom header text above entries
	FooterText    string `json:"footer_text,omitempty"`    // Custom footer text (replaces default)
	UseCodeBlock  bool   `json:"use_code_block,omitempty"` // Wrap entries in code block (default: true for backwards compat)
}

// MatchCloudSaveConfig contains configuration for session-related commands.
type MatchCloudSaveConfig struct {
	// PartyConfigurationName is the AGS party configuration template name for /match command.
	PartyConfigurationName string `json:"party_configuration_name"`
	// VersusConfigurationName is the AGS session configuration template name for /versus command.
	VersusConfigurationName string `json:"versus_configuration_name"`
}

// PartyCloudSaveConfig contains configuration for party creation commands (/party create and /create-party).
type PartyCloudSaveConfig struct {
	// Enabled controls whether party creation commands are available.
	Enabled bool `json:"enabled"`
	// SessionTemplateName is the AGS session configuration template name for party creation.
	SessionTemplateName string `json:"session_template_name"`
	// VoiceChannelCategory is the Discord category ID or name for party voice channels.
	VoiceChannelCategory string `json:"voice_channel_category"`
	// CleanupIntervalSeconds is how often (in seconds) the party validator runs. Default 30s when 0.
	CleanupIntervalSeconds int `json:"cleanup_interval_seconds"`
}

// GameLaunchCloudSaveConfig contains configuration for the Launch Game button.
type GameLaunchCloudSaveConfig struct {
	// LaunchCommands is a map of launch keys to URL/protocols.
	// Example: {"steam": "steam://run/480", "epic": "com.epicgames.launcher://apps/..."}
	LaunchCommands map[string]string `json:"launch_commands"`
	// Enabled controls whether the Launch Game button is shown.
	Enabled bool `json:"enabled"`
}

// ClanSyncCloudSaveConfig contains the clan Discord sync approval state.
// Stored in a separate CloudSave key: extend-discord-clan-sync
type ClanSyncCloudSaveConfig struct {
	MaxSyncedClans int               `json:"max_synced_clans"`
	Requests       []ClanSyncRequest `json:"requests"`
	Meta           *RecordMeta       `json:"__META,omitempty"`
}

// ClanSyncRequest represents a single clan sync request.
type ClanSyncRequest struct {
	ABGroupID          string `json:"ab_group_id"`
	GroupName          string `json:"group_name"`
	RequesterABUserID  string `json:"requester_ab_user_id"`
	RequesterDiscordID string `json:"requester_discord_id"`
	Status             string `json:"status"` // pending, approved, rejected, revoked
	DiscordRoleID      string `json:"discord_role_id,omitempty"`
	RejectReason       string `json:"reject_reason,omitempty"`
	RequestedAt        string `json:"requested_at"`
	DecidedAt          string `json:"decided_at,omitempty"`
	DecidedBy          string `json:"decided_by,omitempty"`
}
