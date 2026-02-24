// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"extend-discord/pkg/rolesync"
)

type Manager struct {
	mu                 sync.RWMutex
	cloudSaveClient    *CloudSaveClient
	currentConfig      *rolesync.EntitlementRoleMappingConfig
	statisticsConfig   *rolesync.StatisticsRoleMappingConfig
	discordRoles       map[string]string // name -> roleID
	rankConfig         *RankCloudSaveConfig
	leaderboardPostCfg *LeaderboardPostConfig
	matchConfig        *MatchCloudSaveConfig
	gameLaunchConfig   *GameLaunchCloudSaveConfig
	partyConfig        *PartyCloudSaveConfig
	clanConfig         *ClanCloudSaveConfig
	namespace          string
	guildID            string
	logger             *slog.Logger
	refreshInterval    time.Duration
}

func NewManager(
	cloudSaveClient *CloudSaveClient,
	namespace string,
	guildID string,
	logger *slog.Logger,
) *Manager {
	return &Manager{
		cloudSaveClient: cloudSaveClient,
		namespace:       namespace,
		guildID:         guildID,
		logger:          logger,
		refreshInterval: DefaultRefreshInterval,
	}
}

func (m *Manager) LoadInitial(ctx context.Context) error {
	cloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			m.logger.Info("config not found in CloudSave, creating empty config",
				"key", GameRecordKey)
			emptyConfig := m.emptyConfig()
			m.mu.Lock()
			m.currentConfig = emptyConfig
			m.mu.Unlock()

			if saveErr := m.saveEmptyConfig(ctx); saveErr != nil {
				m.logger.Warn("failed to save empty config to CloudSave", "error", saveErr)
			} else {
				m.logger.Info("empty config saved to CloudSave", "key", GameRecordKey)
			}
			return nil
		}
		m.logger.Error("failed to load config from CloudSave, using empty config",
			"error", err)
		m.mu.Lock()
		m.currentConfig = m.emptyConfig()
		m.mu.Unlock()
		return nil
	}

	roleSyncConfig, err := rolesync.NewConfigFromData(
		m.namespace,
		m.guildID,
		cloudConfig.RoleSync.Mappings,
	)
	if err != nil {
		m.logger.Error("config from CloudSave is invalid, using empty config",
			"error", err)
		m.mu.Lock()
		m.currentConfig = m.emptyConfig()
		m.mu.Unlock()
		return nil
	}

	// Load statistics role mapping config
	statisticsConfig, err := rolesync.NewStatisticsConfigFromData(
		m.namespace,
		m.guildID,
		cloudConfig.RoleSync.StatisticsMappings,
	)
	if err != nil {
		m.logger.Warn("statistics config from CloudSave is invalid, using empty config",
			"error", err)
		statisticsConfig, _ = rolesync.NewStatisticsConfigFromData(m.namespace, m.guildID, []rolesync.StatisticsRoleMapping{})
	}

	m.mu.Lock()
	m.currentConfig = roleSyncConfig
	m.statisticsConfig = statisticsConfig
	m.discordRoles = cloudConfig.RoleSync.DiscordRoles
	m.rankConfig = cloudConfig.Rank
	m.leaderboardPostCfg = cloudConfig.LeaderboardPost
	m.matchConfig = cloudConfig.Match
	m.gameLaunchConfig = cloudConfig.GameLaunch
	m.partyConfig = cloudConfig.Party
	m.clanConfig = cloudConfig.Clan
	m.mu.Unlock()

	m.logger.Info("config loaded from CloudSave",
		"mappings", len(cloudConfig.RoleSync.Mappings),
		"statistics_mappings", len(cloudConfig.RoleSync.StatisticsMappings),
		"discord_roles", len(cloudConfig.RoleSync.DiscordRoles),
		"has_rank_config", cloudConfig.Rank != nil,
		"has_leaderboard_post_config", cloudConfig.LeaderboardPost != nil,
		"has_match_config", cloudConfig.Match != nil,
		"has_game_launch_config", cloudConfig.GameLaunch != nil,
		"has_party_config", cloudConfig.Party != nil,
		"has_clan_config", cloudConfig.Clan != nil,
		"version", cloudConfig.Version)

	return nil
}

func (m *Manager) emptyConfig() *rolesync.EntitlementRoleMappingConfig {
	config, _ := rolesync.NewConfigFromData(m.namespace, m.guildID, []rolesync.EntitlementRoleMapping{})
	return config
}

func (m *Manager) saveEmptyConfig(ctx context.Context) error {
	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}
	return m.cloudSaveClient.SaveConfig(ctx, cloudConfig)
}

func (m *Manager) Refresh(ctx context.Context) error {
	cloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			return nil // Config doesn't exist yet, keep current
		}
		return err
	}

	roleSyncConfig, err := rolesync.NewConfigFromData(
		m.namespace,
		m.guildID,
		cloudConfig.RoleSync.Mappings,
	)
	if err != nil {
		return fmt.Errorf("invalid config in CloudSave: %w", err)
	}

	// Load statistics role mapping config
	statisticsConfig, err := rolesync.NewStatisticsConfigFromData(
		m.namespace,
		m.guildID,
		cloudConfig.RoleSync.StatisticsMappings,
	)
	if err != nil {
		m.logger.Warn("statistics config from CloudSave is invalid during refresh, using empty config",
			"error", err)
		statisticsConfig, _ = rolesync.NewStatisticsConfigFromData(m.namespace, m.guildID, []rolesync.StatisticsRoleMapping{})
	}

	m.mu.Lock()
	m.currentConfig = roleSyncConfig
	m.statisticsConfig = statisticsConfig
	m.discordRoles = cloudConfig.RoleSync.DiscordRoles
	m.rankConfig = cloudConfig.Rank
	m.leaderboardPostCfg = cloudConfig.LeaderboardPost
	m.matchConfig = cloudConfig.Match
	m.gameLaunchConfig = cloudConfig.GameLaunch
	m.partyConfig = cloudConfig.Party
	m.clanConfig = cloudConfig.Clan
	m.mu.Unlock()

	m.logger.Debug("config refreshed from CloudSave",
		"mappings", len(cloudConfig.RoleSync.Mappings),
		"statistics_mappings", len(cloudConfig.RoleSync.StatisticsMappings),
		"discord_roles", len(cloudConfig.RoleSync.DiscordRoles),
		"has_rank_config", cloudConfig.Rank != nil,
		"has_leaderboard_post_config", cloudConfig.LeaderboardPost != nil,
		"has_match_config", cloudConfig.Match != nil,
		"has_game_launch_config", cloudConfig.GameLaunch != nil,
		"has_party_config", cloudConfig.Party != nil,
		"has_clan_config", cloudConfig.Clan != nil,
		"version", cloudConfig.Version)

	return nil
}

func (m *Manager) StartRefreshLoop(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(m.refreshInterval)
		defer ticker.Stop()

		m.logger.Info("config refresh loop started", "interval", m.refreshInterval)

		for {
			select {
			case <-ctx.Done():
				m.logger.Info("config refresh loop stopped")
				return
			case <-ticker.C:
				if err := m.Refresh(ctx); err != nil {
					m.logger.Error("failed to refresh config", "error", err)
				}
			}
		}
	}()
}

func (m *Manager) GetRoleSyncConfig() *rolesync.EntitlementRoleMappingConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentConfig
}

// GetRankConfig returns the current rank command configuration.
// Returns nil if rank is not configured.
func (m *Manager) GetRankConfig() *RankCloudSaveConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rankConfig
}

// UpdateRankConfig updates the rank configuration and persists to CloudSave.
func (m *Manager) UpdateRankConfig(ctx context.Context, cfg *RankCloudSaveConfig) error {
	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		Rank:      cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	m.mu.Lock()
	m.rankConfig = cfg
	m.mu.Unlock()

	m.logger.Info("rank config updated",
		"leaderboard_id", cfg.LeaderboardID,
		"only_allow_me", cfg.OnlyAllowMe)
	return nil
}

// GetCloudSaveClient returns the CloudSave client for direct config operations.
func (m *Manager) GetCloudSaveClient() *CloudSaveClient {
	return m.cloudSaveClient
}

// GetNamespace returns the configured namespace.
func (m *Manager) GetNamespace() string {
	return m.namespace
}

// GetGuildID returns the configured guild ID.
func (m *Manager) GetGuildID() string {
	return m.guildID
}

// GetRoleMappings returns the current role mappings.
func (m *Manager) GetRoleMappings() []rolesync.EntitlementRoleMapping {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.currentConfig == nil {
		return []rolesync.EntitlementRoleMapping{}
	}
	return m.currentConfig.Mappings
}

// UpdateRoleMappings updates the role mappings and persists to CloudSave.
func (m *Manager) UpdateRoleMappings(ctx context.Context, mappings []rolesync.EntitlementRoleMapping) error {
	// Validate the new mappings
	newConfig, err := rolesync.NewConfigFromData(m.namespace, m.guildID, mappings)
	if err != nil {
		return fmt.Errorf("invalid mappings: %w", err)
	}

	// Get existing config to preserve rank config
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: mappings,
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.currentConfig = newConfig
	m.mu.Unlock()

	m.logger.Info("role mappings updated", "count", len(mappings))
	return nil
}

// GetDiscordRoles returns the configured Discord role name to ID mappings.
func (m *Manager) GetDiscordRoles() map[string]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.discordRoles == nil {
		return map[string]string{}
	}
	// Return a copy to prevent external modification
	result := make(map[string]string, len(m.discordRoles))
	for k, v := range m.discordRoles {
		result[k] = v
	}
	return result
}

// UpdateDiscordRoles updates the Discord role name to ID mappings.
func (m *Manager) UpdateDiscordRoles(ctx context.Context, roles map[string]string) error {
	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings:     []rolesync.EntitlementRoleMapping{},
			DiscordRoles: roles,
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.discordRoles = roles
	m.mu.Unlock()

	m.logger.Info("discord roles updated", "count", len(roles))
	return nil
}

// GetLeaderboardPostConfig returns the current leaderboard post configuration.
// Returns nil if leaderboard post is not configured.
func (m *Manager) GetLeaderboardPostConfig() *LeaderboardPostConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.leaderboardPostCfg
}

// UpdateLeaderboardPostConfig updates the leaderboard post configuration and persists to CloudSave.
func (m *Manager) UpdateLeaderboardPostConfig(ctx context.Context, cfg *LeaderboardPostConfig) error {
	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:         ConfigVersion,
		UpdatedAt:       time.Now().UTC(),
		LeaderboardPost: cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.leaderboardPostCfg = cfg
	m.mu.Unlock()

	m.logger.Info("leaderboard post config updated",
		"leaderboard_id", cfg.LeaderboardID,
		"channel_id", cfg.ChannelID)
	return nil
}

// GetMatchConfig returns the current match command configuration.
// Returns nil if match is not configured.
func (m *Manager) GetMatchConfig() *MatchCloudSaveConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.matchConfig
}

// UpdateMatchConfig updates the match configuration and persists to CloudSave.
func (m *Manager) UpdateMatchConfig(ctx context.Context, cfg *MatchCloudSaveConfig) error {
	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		Match:     cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.matchConfig = cfg
	m.mu.Unlock()

	m.logger.Info("match config updated",
		"party_configuration_name", cfg.PartyConfigurationName,
		"versus_configuration_name", cfg.VersusConfigurationName)
	return nil
}

// GetGameLaunchConfig returns the current game launch configuration.
// Returns nil if game launch is not configured.
func (m *Manager) GetGameLaunchConfig() *GameLaunchCloudSaveConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.gameLaunchConfig
}

// UpdateGameLaunchConfig updates the game launch configuration and persists to CloudSave.
func (m *Manager) UpdateGameLaunchConfig(ctx context.Context, cfg *GameLaunchCloudSaveConfig) error {
	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:    ConfigVersion,
		UpdatedAt:  time.Now().UTC(),
		GameLaunch: cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.gameLaunchConfig = cfg
	m.mu.Unlock()

	m.logger.Info("game launch config updated",
		"launch_commands", len(cfg.LaunchCommands),
		"enabled", cfg.Enabled)
	return nil
}

func (m *Manager) GetPartyConfig() *PartyCloudSaveConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.partyConfig
}

// UpdatePartyConfig updates the party configuration and persists to CloudSave.
func (m *Manager) UpdatePartyConfig(ctx context.Context, cfg *PartyCloudSaveConfig) error {
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		Party:     cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.RoleSync.StatisticsMappings = existingCloudConfig.RoleSync.StatisticsMappings
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	m.mu.Lock()
	m.partyConfig = cfg
	m.mu.Unlock()

	m.logger.Info("party config updated",
		"session_template_name", cfg.SessionTemplateName,
		"voice_channel_category", cfg.VoiceChannelCategory,
		"enabled", cfg.Enabled)
	return nil
}

func (m *Manager) GetClanConfig() *ClanCloudSaveConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.clanConfig == nil {
		return &ClanCloudSaveConfig{
			MaxDiscordSyncedClans: 50,
		}
	}

	return &ClanCloudSaveConfig{
		MaxDiscordSyncedClans:      m.clanConfig.MaxDiscordSyncedClans,
		AdminNotificationChannelID: m.clanConfig.AdminNotificationChannelID,
	}
}

func (m *Manager) UpdateClanConfig(ctx context.Context, cfg *ClanCloudSaveConfig) error {
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		Clan:      cfg,
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings: []rolesync.EntitlementRoleMapping{},
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.RoleSync.StatisticsMappings = existingCloudConfig.RoleSync.StatisticsMappings
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
	}

	if err = m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	m.mu.Lock()
	m.clanConfig = cfg
	m.mu.Unlock()

	m.logger.Info("clan config updated",
		"max_discord_synced_clans", cfg.MaxDiscordSyncedClans,
		"has_admin_notification_channel", cfg.AdminNotificationChannelID != "")
	return nil
}

// GetStatisticsRoleSyncConfig returns the current statistics role sync configuration.
func (m *Manager) GetStatisticsRoleSyncConfig() *rolesync.StatisticsRoleMappingConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.statisticsConfig
}

// GetStatisticsMappings returns the current statistics role mappings.
func (m *Manager) GetStatisticsMappings() []rolesync.StatisticsRoleMapping {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.statisticsConfig == nil {
		return []rolesync.StatisticsRoleMapping{}
	}
	return m.statisticsConfig.Mappings
}

// UpdateStatisticsMappings updates the statistics role mappings and persists to CloudSave.
func (m *Manager) UpdateStatisticsMappings(ctx context.Context, mappings []rolesync.StatisticsRoleMapping) error {
	// Validate the new mappings
	newConfig, err := rolesync.NewStatisticsConfigFromData(m.namespace, m.guildID, mappings)
	if err != nil {
		return fmt.Errorf("invalid mappings: %w", err)
	}

	// Get existing config to preserve other fields
	existingCloudConfig, err := m.cloudSaveClient.GetConfig(ctx)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return fmt.Errorf("failed to get existing config: %w", err)
	}

	// Build new cloud config
	cloudConfig := &CloudSaveConfig{
		Version:   ConfigVersion,
		UpdatedAt: time.Now().UTC(),
		RoleSync: RoleSyncCloudSaveConfig{
			Mappings:           []rolesync.EntitlementRoleMapping{},
			StatisticsMappings: mappings,
		},
		Meta: &RecordMeta{
			SetBy: SetByServer,
		},
	}

	// Preserve existing config fields
	if existingCloudConfig != nil {
		cloudConfig.RoleSync.Mappings = existingCloudConfig.RoleSync.Mappings
		cloudConfig.RoleSync.DiscordRoles = existingCloudConfig.RoleSync.DiscordRoles
		cloudConfig.Rank = existingCloudConfig.Rank
		cloudConfig.LeaderboardPost = existingCloudConfig.LeaderboardPost
		cloudConfig.Match = existingCloudConfig.Match
		cloudConfig.GameLaunch = existingCloudConfig.GameLaunch
		cloudConfig.Party = existingCloudConfig.Party
		cloudConfig.Clan = existingCloudConfig.Clan
	}

	// Save to CloudSave
	if err := m.cloudSaveClient.SaveConfig(ctx, cloudConfig); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Update in-memory config
	m.mu.Lock()
	m.statisticsConfig = newConfig
	m.mu.Unlock()

	m.logger.Info("statistics role mappings updated", "count", len(mappings))
	return nil
}
