// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package config

import "log/slog"

// NewManagerForTest creates a Manager suitable for unit tests (no CloudSave dependency).
// The returned Manager has no cloudSaveClient, so methods that persist to CloudSave
// (UpdateClanSyncConfig, UpdateRoleMappings, etc.) will panic. Use
// SetClanSyncConfigForTest to set in-memory state directly.
func NewManagerForTest(namespace, guildID string, logger *slog.Logger) *Manager {
	return &Manager{
		namespace: namespace,
		guildID:   guildID,
		logger:    logger,
	}
}

// SetClanSyncConfigForTest sets the in-memory clan sync config without persisting.
func (m *Manager) SetClanSyncConfigForTest(cfg *ClanSyncCloudSaveConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clanSyncConfig = cfg
}
