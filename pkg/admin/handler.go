// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"extend-discord/pkg/config"
	"extend-discord/pkg/discord"
	"extend-discord/pkg/rolesync"
)

// Handler handles admin HTTP endpoints.
type Handler struct {
	authService   *AuthService
	configManager *config.Manager
	discordClient *discord.RoleClient
	logger        *slog.Logger
}

// NewHandler creates a new admin handler.
func NewHandler(
	authService *AuthService,
	configManager *config.Manager,
	discordClient *discord.RoleClient,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		authService:   authService,
		configManager: configManager,
		discordClient: discordClient,
		logger:        logger,
	}
}

// requireAuth is a helper that checks authentication and returns the user.
// Returns nil if authentication failed (response already sent).
func (h *Handler) requireAuth(w http.ResponseWriter, r *http.Request) *User {
	result, err := h.authService.CheckAuth(r.Context(), r)
	if err != nil {
		h.logger.Error("auth check failed", "error", err)
		h.sendError(w, http.StatusInternalServerError, "auth_check_failed", "Failed to check authentication")
		return nil
	}

	if !result.Authenticated {
		h.sendError(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return nil
	}

	return result.User
}

// HandleAuthCheck handles GET /discord/admin/api/auth/check.
// Validates the access_token cookie and returns auth status.
func (h *Handler) HandleAuthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is allowed")
		return
	}

	if h.authService.IsAuthDisabled() {
		h.logger.Warn("Admin auth is DISABLED - development mode only")
	}

	result, err := h.authService.CheckAuth(r.Context(), r)
	if err != nil {
		h.logger.Error("auth check failed", "error", err)
		h.sendError(w, http.StatusInternalServerError, "auth_check_failed", "Failed to check authentication")
		return
	}

	if result.Authenticated {
		h.logger.Info("admin auth successful", "user_id", result.User.UserID, "display_name", result.User.DisplayName)
	} else {
		h.logger.Info("admin auth failed", "reason", result.Reason)
	}

	h.sendJSON(w, http.StatusOK, result)
}

// HandleConfig handles GET /discord/admin/api/config.
func (h *Handler) HandleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is allowed")
		return
	}

	if user := h.requireAuth(w, r); user == nil {
		return
	}

	response := ConfigResponse{
		Namespace: h.configManager.GetNamespace(),
		GuildID:   h.configManager.GetGuildID(),
	}

	h.sendJSON(w, http.StatusOK, response)
}

// HandleRoleMappings handles /discord/admin/api/role-mappings endpoints.
func (h *Handler) HandleRoleMappings(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	// Check if there's a SKU in the path
	path := r.URL.Path
	sku := ""
	if idx := strings.LastIndex(path, "/role-mappings/"); idx != -1 {
		sku = path[idx+len("/role-mappings/"):]
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetRoleMappings(w, r)
	case http.MethodPost:
		h.handleCreateRoleMapping(w, r)
	case http.MethodPut:
		if sku == "" {
			h.sendError(w, http.StatusBadRequest, "missing_sku", "SKU is required for updates")
			return
		}
		h.handleUpdateRoleMapping(w, r, sku)
	case http.MethodDelete:
		if sku == "" {
			h.sendError(w, http.StatusBadRequest, "missing_sku", "SKU is required for deletion")
			return
		}
		h.handleDeleteRoleMapping(w, r, sku)
	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetRoleMappings(w http.ResponseWriter, _ *http.Request) {
	mappings := h.configManager.GetRoleMappings()

	apiMappings := make([]RoleMapping, len(mappings))
	for i, m := range mappings {
		apiMappings[i] = RoleMapping{
			EntitlementSKU: m.EntitlementSKU,
			DiscordRoles:   m.DiscordRoles,
			Enabled:        m.Enabled,
		}
	}

	response := RoleMappingsResponse{
		Mappings: apiMappings,
		Total:    len(apiMappings),
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleCreateRoleMapping(w http.ResponseWriter, r *http.Request) {
	var req CreateRoleMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	if req.EntitlementSKU == "" {
		h.sendError(w, http.StatusBadRequest, "missing_sku", "entitlementSku is required")
		return
	}
	if len(req.DiscordRoles) == 0 {
		h.sendError(w, http.StatusBadRequest, "missing_roles", "discordRoles is required")
		return
	}

	// Get current mappings
	currentMappings := h.configManager.GetRoleMappings()

	// Check if SKU already exists
	for _, m := range currentMappings {
		if m.EntitlementSKU == req.EntitlementSKU {
			h.sendError(w, http.StatusConflict, "sku_exists", "Mapping for this SKU already exists")
			return
		}
	}

	// Add new mapping
	newMapping := rolesync.EntitlementRoleMapping{
		EntitlementSKU: req.EntitlementSKU,
		DiscordRoles:   req.DiscordRoles,
		Enabled:        req.Enabled,
	}
	updatedMappings := append(currentMappings, newMapping)

	// Save
	if err := h.configManager.UpdateRoleMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to create role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save mapping")
		return
	}

	h.logger.Info("role mapping created", "sku", req.EntitlementSKU)
	h.sendJSON(w, http.StatusCreated, RoleMapping{
		EntitlementSKU: req.EntitlementSKU,
		DiscordRoles:   req.DiscordRoles,
		Enabled:        req.Enabled,
	})
}

func (h *Handler) handleUpdateRoleMapping(w http.ResponseWriter, r *http.Request, sku string) {
	var req UpdateRoleMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	// Get current mappings
	currentMappings := h.configManager.GetRoleMappings()

	// Find and update the mapping
	found := false
	updatedMappings := make([]rolesync.EntitlementRoleMapping, len(currentMappings))
	for i, m := range currentMappings {
		if m.EntitlementSKU == sku {
			found = true
			updatedMappings[i] = m
			if len(req.DiscordRoles) > 0 {
				updatedMappings[i].DiscordRoles = req.DiscordRoles
			}
			if req.Enabled != nil {
				updatedMappings[i].Enabled = *req.Enabled
			}
		} else {
			updatedMappings[i] = m
		}
	}

	if !found {
		h.sendError(w, http.StatusNotFound, "not_found", "Mapping not found")
		return
	}

	// Save
	if err := h.configManager.UpdateRoleMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to update role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save mapping")
		return
	}

	// Return updated mapping
	for _, m := range updatedMappings {
		if m.EntitlementSKU == sku {
			h.logger.Info("role mapping updated", "sku", sku)
			h.sendJSON(w, http.StatusOK, RoleMapping{
				EntitlementSKU: m.EntitlementSKU,
				DiscordRoles:   m.DiscordRoles,
				Enabled:        m.Enabled,
			})
			return
		}
	}
}

func (h *Handler) handleDeleteRoleMapping(w http.ResponseWriter, r *http.Request, sku string) {
	// Get current mappings
	currentMappings := h.configManager.GetRoleMappings()

	// Find and remove the mapping
	found := false
	updatedMappings := make([]rolesync.EntitlementRoleMapping, 0, len(currentMappings)-1)
	for _, m := range currentMappings {
		if m.EntitlementSKU == sku {
			found = true
			continue
		}
		updatedMappings = append(updatedMappings, m)
	}

	if !found {
		h.sendError(w, http.StatusNotFound, "not_found", "Mapping not found")
		return
	}

	// Save
	if err := h.configManager.UpdateRoleMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to delete role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to delete mapping")
		return
	}

	h.logger.Info("role mapping deleted", "sku", sku)
	w.WriteHeader(http.StatusNoContent)
}

// HandleDiscordRoleAliases handles /discord/admin/api/discord-role-aliases endpoints.
func (h *Handler) HandleDiscordRoleAliases(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		roles := h.configManager.GetDiscordRoles()
		h.sendJSON(w, http.StatusOK, DiscordRoleAliasesResponse{Roles: roles})

	case http.MethodPut:
		var req UpdateDiscordRoleAliasesRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
			return
		}

		if err := h.configManager.UpdateDiscordRoles(r.Context(), req.Roles); err != nil {
			h.logger.Error("failed to update discord role aliases", "error", err)
			h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save discord roles")
			return
		}

		h.logger.Info("discord role aliases updated", "count", len(req.Roles))
		h.sendJSON(w, http.StatusOK, DiscordRoleAliasesResponse{Roles: req.Roles})

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

// HandleDiscordRoles handles GET /discord/admin/api/discord/roles.
func (h *Handler) HandleDiscordRoles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET is allowed")
		return
	}

	if user := h.requireAuth(w, r); user == nil {
		return
	}

	guildID := h.configManager.GetGuildID()
	if guildID == "" {
		h.sendError(w, http.StatusBadRequest, "no_guild", "No Discord guild configured")
		return
	}

	roles, err := h.discordClient.GetGuildRoles(r.Context(), guildID)
	if err != nil {
		h.logger.Error("failed to get Discord roles", "error", err)
		h.sendError(w, http.StatusInternalServerError, "discord_error", "Failed to get Discord roles")
		return
	}

	// Filter out managed roles (bots) and @everyone (position 0)
	apiRoles := make([]DiscordRole, 0, len(roles))
	for _, role := range roles {
		if role.Managed || role.Position == 0 {
			continue
		}
		apiRoles = append(apiRoles, DiscordRole{
			ID:       role.ID,
			Name:     role.Name,
			Color:    role.Color,
			Position: role.Position,
		})
	}

	h.sendJSON(w, http.StatusOK, DiscordRolesResponse{
		Roles: apiRoles,
	})
}

// sendJSON sends a JSON response.
func (h *Handler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", "error", err)
	}
}

// ErrorResponse is the response for errors.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// sendError sends an error response.
func (h *Handler) sendError(w http.ResponseWriter, status int, errorCode, message string) {
	h.sendJSON(w, status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}

// HandleLeaderboardPostConfig handles /discord/admin/api/leaderboard-post endpoints.
func (h *Handler) HandleLeaderboardPostConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetLeaderboardPostConfig(w)

	case http.MethodPut:
		h.handleUpdateLeaderboardPostConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetLeaderboardPostConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetLeaderboardPostConfig()

	response := LeaderboardPostConfigResponse{}
	if cfg != nil {
		response.LeaderboardID = cfg.LeaderboardID
		response.CycleID = cfg.CycleID
		response.ChannelID = cfg.ChannelID
		response.TopN = cfg.TopN
		response.EmbedTitle = cfg.EmbedTitle
		response.EmbedColor = cfg.EmbedColor
		response.EntryFormat = cfg.EntryFormat
		response.MentionLinked = cfg.MentionLinked
		response.HeaderText = cfg.HeaderText
		response.FooterText = cfg.FooterText
		response.UseCodeBlock = cfg.UseCodeBlock
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpdateLeaderboardPostConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateLeaderboardPostConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	// Validation
	if req.TopN < 1 || req.TopN > 50 {
		h.sendError(w, http.StatusBadRequest, "invalid_top_n", "topN must be between 1 and 50")
		return
	}

	cfg := &config.LeaderboardPostConfig{
		LeaderboardID: req.LeaderboardID,
		CycleID:       req.CycleID,
		ChannelID:     req.ChannelID,
		TopN:          req.TopN,
		EmbedTitle:    req.EmbedTitle,
		EmbedColor:    req.EmbedColor,
		EntryFormat:   req.EntryFormat,
		MentionLinked: req.MentionLinked,
		HeaderText:    req.HeaderText,
		FooterText:    req.FooterText,
		UseCodeBlock:  req.UseCodeBlock,
	}

	if err := h.configManager.UpdateLeaderboardPostConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update leaderboard post config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save leaderboard post config")
		return
	}

	h.logger.Info("leaderboard post config updated",
		"leaderboard_id", req.LeaderboardID,
		"cycle_id", req.CycleID,
		"channel_id", req.ChannelID,
		"mention_linked", req.MentionLinked)

	h.sendJSON(w, http.StatusOK, LeaderboardPostConfigResponse{
		LeaderboardID: req.LeaderboardID,
		CycleID:       req.CycleID,
		ChannelID:     req.ChannelID,
		TopN:          req.TopN,
		EmbedTitle:    req.EmbedTitle,
		EmbedColor:    req.EmbedColor,
		EntryFormat:   req.EntryFormat,
		MentionLinked: req.MentionLinked,
		HeaderText:    req.HeaderText,
		FooterText:    req.FooterText,
		UseCodeBlock:  req.UseCodeBlock,
	})
}

// HandleRankConfig handles /discord/admin/api/rank endpoints.
func (h *Handler) HandleRankConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetRankConfig(w)

	case http.MethodPut:
		h.handleUpdateRankConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetRankConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetRankConfig()
	response := RankConfigResponse{}
	if cfg != nil {
		response.OnlyAllowMe = cfg.OnlyAllowMe
		response.LeaderboardID = cfg.LeaderboardID
		response.StatisticKeys = cfg.StatisticKeys
		response.BotMessage = cfg.BotMessage
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpdateRankConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateRankConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	leaderboardID := strings.TrimSpace(req.LeaderboardID)
	botMessage := strings.TrimSpace(req.BotMessage)
	statKeys := make([]string, 0, len(req.StatisticKeys))
	for _, key := range req.StatisticKeys {
		trimmed := strings.TrimSpace(key)
		if trimmed == "" {
			continue
		}
		statKeys = append(statKeys, trimmed)
	}

	if leaderboardID == "" {
		h.sendError(w, http.StatusBadRequest, "invalid_leaderboard_id", "leaderboardId is required")
		return
	}
	if len(statKeys) == 0 {
		h.sendError(w, http.StatusBadRequest, "invalid_statistic_keys", "statisticKeys must not be empty")
		return
	}
	if botMessage == "" {
		h.sendError(w, http.StatusBadRequest, "invalid_bot_message", "botMessage is required")
		return
	}

	cfg := &config.RankCloudSaveConfig{
		OnlyAllowMe:   req.OnlyAllowMe,
		LeaderboardID: leaderboardID,
		StatisticKeys: statKeys,
		BotMessage:    botMessage,
	}

	if err := h.configManager.UpdateRankConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update rank config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save rank config")
		return
	}

	h.logger.Info("rank config updated",
		"leaderboard_id", leaderboardID,
		"only_allow_me", req.OnlyAllowMe,
		"statistic_keys", len(statKeys))

	h.sendJSON(w, http.StatusOK, RankConfigResponse{
		OnlyAllowMe:   req.OnlyAllowMe,
		LeaderboardID: leaderboardID,
		StatisticKeys: statKeys,
		BotMessage:    botMessage,
	})
}

// HandleMatchConfig handles /discord/admin/api/match endpoints.
func (h *Handler) HandleMatchConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetMatchConfig(w)

	case http.MethodPut:
		h.handleUpdateMatchConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetMatchConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetMatchConfig()
	response := MatchConfigResponse{}
	if cfg != nil {
		response.PartyConfigurationName = cfg.PartyConfigurationName
		response.VersusConfigurationName = cfg.VersusConfigurationName
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpdateMatchConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateMatchConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	partyConfigName := strings.TrimSpace(req.PartyConfigurationName)
	versusConfigName := strings.TrimSpace(req.VersusConfigurationName)

	cfg := &config.MatchCloudSaveConfig{
		PartyConfigurationName:  partyConfigName,
		VersusConfigurationName: versusConfigName,
	}

	if err := h.configManager.UpdateMatchConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update match config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save match config")
		return
	}

	h.logger.Info("match config updated",
		"party_config_name", partyConfigName,
		"versus_config_name", versusConfigName)

	h.sendJSON(w, http.StatusOK, MatchConfigResponse{
		PartyConfigurationName:  partyConfigName,
		VersusConfigurationName: versusConfigName,
	})
}

// HandlePartyConfig handles /discord/admin/api/party endpoints.
func (h *Handler) HandlePartyConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetPartyConfig(w)

	case http.MethodPut:
		h.handleUpdatePartyConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

// HandleClanConfig handles /discord/admin/api/clan endpoints.
func (h *Handler) HandleClanConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetClanConfig(w)

	case http.MethodPut:
		h.handleUpdateClanConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetClanConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetClanConfig()
	if cfg == nil {
		cfg = &config.ClanCloudSaveConfig{
			MaxDiscordSyncedClans: 50,
		}
	}

	h.sendJSON(w, http.StatusOK, ClanConfigResponse{
		MaxDiscordSyncedClans:      cfg.MaxDiscordSyncedClans,
		AdminNotificationChannelID: cfg.AdminNotificationChannelID,
	})
}

func (h *Handler) handleUpdateClanConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateClanConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	if err := validateClanConfigRequest(req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_clan_config", err.Error())
		return
	}

	adminChannelID := normalizeAdminChannelID(req.AdminNotificationChannelID)
	cfg := &config.ClanCloudSaveConfig{
		MaxDiscordSyncedClans:      req.MaxDiscordSyncedClans,
		AdminNotificationChannelID: adminChannelID,
	}

	if err := h.configManager.UpdateClanConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update clan config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save clan config")
		return
	}

	h.sendJSON(w, http.StatusOK, ClanConfigResponse{
		MaxDiscordSyncedClans:      cfg.MaxDiscordSyncedClans,
		AdminNotificationChannelID: cfg.AdminNotificationChannelID,
	})
}

func (h *Handler) handleGetPartyConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetPartyConfig()
	response := PartyConfigResponse{}
	if cfg != nil {
		response.Enabled = cfg.Enabled
		response.SessionTemplateName = cfg.SessionTemplateName
		response.VoiceChannelCategory = cfg.VoiceChannelCategory
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpdatePartyConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdatePartyConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}
	if err := validatePartyConfigRequest(req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_party_config", err.Error())
		return
	}

	cfg := &config.PartyCloudSaveConfig{
		Enabled:              req.Enabled,
		SessionTemplateName:  strings.TrimSpace(req.SessionTemplateName),
		VoiceChannelCategory: strings.TrimSpace(req.VoiceChannelCategory),
	}

	if err := h.configManager.UpdatePartyConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update party config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save party config")
		return
	}

	h.sendJSON(w, http.StatusOK, PartyConfigResponse{
		Enabled:              cfg.Enabled,
		SessionTemplateName:  cfg.SessionTemplateName,
		VoiceChannelCategory: cfg.VoiceChannelCategory,
	})
}

func validatePartyConfigRequest(req UpdatePartyConfigRequest) error {
	if strings.TrimSpace(req.SessionTemplateName) == "" {
		return errors.New("sessionTemplateName is required")
	}
	if strings.TrimSpace(req.VoiceChannelCategory) == "" {
		return errors.New("voiceChannelCategory is required")
	}
	return nil
}

func validateClanConfigRequest(req UpdateClanConfigRequest) error {
	const discordRoleHardLimit = 250

	if req.MaxDiscordSyncedClans <= 0 {
		return errors.New("maxDiscordSyncedClans must be greater than 0")
	}
	if req.MaxDiscordSyncedClans > discordRoleHardLimit {
		return fmt.Errorf("maxDiscordSyncedClans must be less than or equal to %d", discordRoleHardLimit)
	}

	channelID := normalizeAdminChannelID(req.AdminNotificationChannelID)
	if channelID != "" {
		for _, r := range channelID {
			if r < '0' || r > '9' {
				return errors.New("adminNotificationChannelId must be a Discord channel ID")
			}
		}
	}
	return nil
}

func normalizeAdminChannelID(raw string) string {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(value, "<#") && strings.HasSuffix(value, ">") && len(value) > 3 {
		value = value[2 : len(value)-1]
	}
	return strings.TrimSpace(value)
}

// HandleGameLaunchConfig handles /discord/admin/api/game-launch endpoints.
func (h *Handler) HandleGameLaunchConfig(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetGameLaunchConfig(w)

	case http.MethodPut:
		h.handleUpdateGameLaunchConfig(w, r)

	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetGameLaunchConfig(w http.ResponseWriter) {
	cfg := h.configManager.GetGameLaunchConfig()
	response := GameLaunchConfigResponse{}
	if cfg != nil {
		response.LaunchCommands = cfg.LaunchCommands
		response.Enabled = cfg.Enabled
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpdateGameLaunchConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateGameLaunchConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	var launchCommands map[string]string
	if req.LaunchCommands != nil {
		launchCommands = make(map[string]string, len(req.LaunchCommands))
		for key, value := range req.LaunchCommands {
			trimmedKey := strings.TrimSpace(key)
			trimmedValue := strings.TrimSpace(value)
			if trimmedKey == "" {
				h.sendError(w, http.StatusBadRequest, "invalid_launch_key", "Launch command key cannot be empty")
				return
			}
			if trimmedValue == "" {
				h.sendError(w, http.StatusBadRequest, "invalid_launch_value", "Launch command value cannot be empty")
				return
			}
			launchCommands[trimmedKey] = trimmedValue
		}
	}

	if req.Enabled && len(launchCommands) == 0 {
		h.sendError(w, http.StatusBadRequest, "missing_launch_commands", "Launch commands are required when enabled")
		return
	}

	cfg := &config.GameLaunchCloudSaveConfig{
		LaunchCommands: launchCommands,
		Enabled:        req.Enabled,
	}

	if err := h.configManager.UpdateGameLaunchConfig(r.Context(), cfg); err != nil {
		h.logger.Error("failed to update game launch config", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save game launch config")
		return
	}

	h.logger.Info("game launch config updated",
		"launch_commands", len(launchCommands),
		"enabled", req.Enabled)

	h.sendJSON(w, http.StatusOK, GameLaunchConfigResponse{
		LaunchCommands: launchCommands,
		Enabled:        req.Enabled,
	})
}

// HandleStatisticsRoleMappings handles /discord/admin/api/statistics-role-mappings endpoints.
func (h *Handler) HandleStatisticsRoleMappings(w http.ResponseWriter, r *http.Request) {
	user := h.requireAuth(w, r)
	if user == nil {
		return
	}

	// Check if there's an ID in the path
	path := r.URL.Path
	id := ""
	if idx := strings.LastIndex(path, "/statistics-role-mappings/"); idx != -1 {
		id = path[idx+len("/statistics-role-mappings/"):]
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetStatisticsRoleMappings(w)
	case http.MethodPost:
		h.handleCreateStatisticsRoleMapping(w, r)
	case http.MethodPut:
		if id == "" {
			h.sendError(w, http.StatusBadRequest, "missing_id", "ID is required for updates")
			return
		}
		h.handleUpdateStatisticsRoleMapping(w, r, id)
	case http.MethodDelete:
		if id == "" {
			h.sendError(w, http.StatusBadRequest, "missing_id", "ID is required for deletion")
			return
		}
		h.handleDeleteStatisticsRoleMapping(w, r, id)
	default:
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) handleGetStatisticsRoleMappings(w http.ResponseWriter) {
	mappings := h.configManager.GetStatisticsMappings()

	apiMappings := make([]StatisticsRoleMapping, len(mappings))
	for i, m := range mappings {
		apiMappings[i] = StatisticsRoleMapping{
			ID:           m.ID,
			StatCode:     m.StatCode,
			Operator:     string(m.Operator),
			Threshold:    m.Threshold,
			DiscordRoles: m.DiscordRoles,
			Enabled:      m.Enabled,
		}
	}

	response := StatisticsRoleMappingsResponse{
		Mappings: apiMappings,
		Total:    len(apiMappings),
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *Handler) handleCreateStatisticsRoleMapping(w http.ResponseWriter, r *http.Request) {
	var req CreateStatisticsRoleMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	if req.StatCode == "" {
		h.sendError(w, http.StatusBadRequest, "missing_stat_code", "statCode is required")
		return
	}
	if !rolesync.IsValidOperator(rolesync.ComparisonOperator(req.Operator)) {
		h.sendError(w, http.StatusBadRequest, "invalid_operator", "operator must be one of: gte, gt, lte, lt, eq")
		return
	}
	if len(req.DiscordRoles) == 0 {
		h.sendError(w, http.StatusBadRequest, "missing_roles", "discordRoles is required")
		return
	}

	// Get current mappings
	currentMappings := h.configManager.GetStatisticsMappings()

	// Generate ID for the new mapping
	newID := rolesync.GenerateMappingID(req.StatCode, rolesync.ComparisonOperator(req.Operator), req.Threshold)

	// Check if ID already exists
	for _, m := range currentMappings {
		if m.ID == newID {
			h.sendError(w, http.StatusConflict, "mapping_exists", "A mapping with the same stat code, operator, and threshold already exists")
			return
		}
	}

	// Add new mapping
	newMapping := rolesync.StatisticsRoleMapping{
		ID:           newID,
		StatCode:     req.StatCode,
		Operator:     rolesync.ComparisonOperator(req.Operator),
		Threshold:    req.Threshold,
		DiscordRoles: req.DiscordRoles,
		Enabled:      req.Enabled,
	}
	updatedMappings := append(currentMappings, newMapping)

	// Save
	if err := h.configManager.UpdateStatisticsMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to create statistics role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save mapping")
		return
	}

	h.logger.Info("statistics role mapping created", "id", newID, "stat_code", req.StatCode)
	h.sendJSON(w, http.StatusCreated, StatisticsRoleMapping{
		ID:           newID,
		StatCode:     req.StatCode,
		Operator:     req.Operator,
		Threshold:    req.Threshold,
		DiscordRoles: req.DiscordRoles,
		Enabled:      req.Enabled,
	})
}

func (h *Handler) handleUpdateStatisticsRoleMapping(w http.ResponseWriter, r *http.Request, id string) {
	var req UpdateStatisticsRoleMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return
	}

	// Get current mappings
	currentMappings := h.configManager.GetStatisticsMappings()

	// Find and update the mapping
	found := false
	updatedMappings := make([]rolesync.StatisticsRoleMapping, len(currentMappings))
	var updatedMapping rolesync.StatisticsRoleMapping

	for i, m := range currentMappings {
		if m.ID == id {
			found = true
			updatedMappings[i] = m

			if req.StatCode != nil {
				updatedMappings[i].StatCode = *req.StatCode
			}
			if req.Operator != nil {
				if !rolesync.IsValidOperator(rolesync.ComparisonOperator(*req.Operator)) {
					h.sendError(w, http.StatusBadRequest, "invalid_operator", "operator must be one of: gte, gt, lte, lt, eq")
					return
				}
				updatedMappings[i].Operator = rolesync.ComparisonOperator(*req.Operator)
			}
			if req.Threshold != nil {
				updatedMappings[i].Threshold = *req.Threshold
			}
			if len(req.DiscordRoles) > 0 {
				updatedMappings[i].DiscordRoles = req.DiscordRoles
			}
			if req.Enabled != nil {
				updatedMappings[i].Enabled = *req.Enabled
			}

			updatedMapping = updatedMappings[i]
		} else {
			updatedMappings[i] = m
		}
	}

	if !found {
		h.sendError(w, http.StatusNotFound, "not_found", "Mapping not found")
		return
	}

	// Save
	if err := h.configManager.UpdateStatisticsMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to update statistics role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to save mapping")
		return
	}

	h.logger.Info("statistics role mapping updated", "id", id)
	h.sendJSON(w, http.StatusOK, StatisticsRoleMapping{
		ID:           updatedMapping.ID,
		StatCode:     updatedMapping.StatCode,
		Operator:     string(updatedMapping.Operator),
		Threshold:    updatedMapping.Threshold,
		DiscordRoles: updatedMapping.DiscordRoles,
		Enabled:      updatedMapping.Enabled,
	})
}

func (h *Handler) handleDeleteStatisticsRoleMapping(w http.ResponseWriter, r *http.Request, id string) {
	// Get current mappings
	currentMappings := h.configManager.GetStatisticsMappings()

	// Find and remove the mapping
	found := false
	updatedMappings := make([]rolesync.StatisticsRoleMapping, 0, len(currentMappings)-1)
	for _, m := range currentMappings {
		if m.ID == id {
			found = true
			continue
		}
		updatedMappings = append(updatedMappings, m)
	}

	if !found {
		h.sendError(w, http.StatusNotFound, "not_found", "Mapping not found")
		return
	}

	// Save
	if err := h.configManager.UpdateStatisticsMappings(r.Context(), updatedMappings); err != nil {
		h.logger.Error("failed to delete statistics role mapping", "error", err)
		h.sendError(w, http.StatusInternalServerError, "save_failed", "Failed to delete mapping")
		return
	}

	h.logger.Info("statistics role mapping deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}
