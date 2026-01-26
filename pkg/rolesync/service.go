// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package rolesync

import (
	"context"
	"errors"
	"sort"
)

type EntitlementFetcher interface {
	ListUserEntitlementSKUs(ctx context.Context, namespace, userID string) ([]string, error)
}

type StatisticsFetcher interface {
	GetUserStatItems(ctx context.Context, namespace, userID string, statCodes []string) (map[string]float64, error)
}

type DiscordRoleClient interface {
	GetMemberRoles(ctx context.Context, guildID, userID string) ([]string, error)
	AddMemberRole(ctx context.Context, guildID, userID, roleID string) error
	RemoveMemberRole(ctx context.Context, guildID, userID, roleID string) error
}

type ConfigProvider interface {
	GetRoleSyncConfig() *EntitlementRoleMappingConfig
}

type StatisticsConfigProvider interface {
	GetStatisticsRoleSyncConfig() *StatisticsRoleMappingConfig
}

type Service struct {
	config             *EntitlementRoleMappingConfig
	configProvider     ConfigProvider
	statsProvider      StatisticsConfigProvider
	entitlements       EntitlementFetcher
	statistics         StatisticsFetcher
	discord            DiscordRoleClient
}

type SyncResult struct {
	Added   []string
	Removed []string
}

func NewService(
	config *EntitlementRoleMappingConfig,
	entitlements EntitlementFetcher,
	discord DiscordRoleClient,
) *Service {
	return &Service{
		config:       config,
		entitlements: entitlements,
		discord:      discord,
	}
}

func NewServiceWithProvider(
	provider ConfigProvider,
	entitlements EntitlementFetcher,
	discord DiscordRoleClient,
) *Service {
	return &Service{
		configProvider: provider,
		entitlements:   entitlements,
		discord:        discord,
	}
}

func NewServiceWithStatistics(
	configProvider ConfigProvider,
	statsProvider StatisticsConfigProvider,
	entitlements EntitlementFetcher,
	statistics StatisticsFetcher,
	discord DiscordRoleClient,
) *Service {
	return &Service{
		configProvider: configProvider,
		statsProvider:  statsProvider,
		entitlements:   entitlements,
		statistics:     statistics,
		discord:        discord,
	}
}

func (s *Service) SyncUserRoles(ctx context.Context, userID, discordID string) (*SyncResult, error) {
	if userID == "" {
		return nil, errors.New("userID is required")
	}
	if discordID == "" {
		return nil, errors.New("discordID is required")
	}

	entitlementConfig := s.getConfig()
	statsConfig := s.getStatsConfig()

	if entitlementConfig == nil && statsConfig == nil {
		return nil, errors.New("role sync service not configured")
	}

	// Determine namespace and guildID from whichever config is available
	var namespace, guildID string
	if entitlementConfig != nil {
		namespace = entitlementConfig.Namespace
		guildID = entitlementConfig.GuildID
	} else {
		namespace = statsConfig.Namespace
		guildID = statsConfig.GuildID
	}

	// Collect expected roles and managed roles from both sources
	expectedRoles := make(map[string]struct{})
	managedRoles := make(map[string]struct{})

	// Process entitlement-based role mappings
	if entitlementConfig != nil && s.entitlements != nil {
		entitlementSKUs, err := s.entitlements.ListUserEntitlementSKUs(ctx, namespace, userID)
		if err != nil {
			return nil, err
		}

		for _, roleID := range entitlementConfig.ExpectedRoles(entitlementSKUs) {
			expectedRoles[roleID] = struct{}{}
		}

		for roleID := range entitlementConfig.ManagedRoleIDs() {
			managedRoles[roleID] = struct{}{}
		}
	}

	// Process statistics-based role mappings
	if statsConfig != nil && s.statistics != nil {
		statCodes := statsConfig.GetRequiredStatCodes()
		if len(statCodes) > 0 {
			userStats, err := s.statistics.GetUserStatItems(ctx, namespace, userID, statCodes)
			if err != nil {
				return nil, err
			}

			for _, roleID := range statsConfig.ExpectedRoles(userStats) {
				expectedRoles[roleID] = struct{}{}
			}

			for roleID := range statsConfig.ManagedRoleIDs() {
				managedRoles[roleID] = struct{}{}
			}
		}
	}

	// Get current Discord roles
	currentRoles, err := s.discord.GetMemberRoles(ctx, guildID, discordID)
	if err != nil {
		return nil, err
	}

	// Convert expected roles map to slice
	expectedRolesList := make([]string, 0, len(expectedRoles))
	for roleID := range expectedRoles {
		expectedRolesList = append(expectedRolesList, roleID)
	}

	toAdd, toRemove := diffRoles(expectedRolesList, currentRoles, managedRoles)
	for _, roleID := range toAdd {
		if err := s.discord.AddMemberRole(ctx, guildID, discordID, roleID); err != nil {
			return nil, err
		}
	}

	for _, roleID := range toRemove {
		if err := s.discord.RemoveMemberRole(ctx, guildID, discordID, roleID); err != nil {
			return nil, err
		}
	}

	sort.Strings(toAdd)
	sort.Strings(toRemove)

	return &SyncResult{Added: toAdd, Removed: toRemove}, nil
}

func (s *Service) getConfig() *EntitlementRoleMappingConfig {
	if s == nil {
		return nil
	}
	if s.configProvider != nil {
		return s.configProvider.GetRoleSyncConfig()
	}
	return s.config
}

func (s *Service) getStatsConfig() *StatisticsRoleMappingConfig {
	if s == nil || s.statsProvider == nil {
		return nil
	}
	return s.statsProvider.GetStatisticsRoleSyncConfig()
}

func diffRoles(expected []string, current []string, managed map[string]struct{}) ([]string, []string) {
	expectedSet := make(map[string]struct{}, len(expected))
	for _, roleID := range expected {
		expectedSet[roleID] = struct{}{}
	}

	currentSet := make(map[string]struct{}, len(current))
	for _, roleID := range current {
		currentSet[roleID] = struct{}{}
	}

	toAdd := make([]string, 0)
	for roleID := range expectedSet {
		if _, exists := currentSet[roleID]; !exists {
			toAdd = append(toAdd, roleID)
		}
	}

	toRemove := make([]string, 0)
	for roleID := range currentSet {
		if _, isManaged := managed[roleID]; !isManaged {
			continue
		}
		if _, expectedRole := expectedSet[roleID]; !expectedRole {
			toRemove = append(toRemove, roleID)
		}
	}

	return toAdd, toRemove
}
