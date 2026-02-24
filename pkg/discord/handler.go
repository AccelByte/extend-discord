// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"extend-discord/pkg/ags"
	"extend-discord/pkg/clan"
	"extend-discord/pkg/config"
	"extend-discord/pkg/rolesync"
	"extend-discord/pkg/usertoken"
	"extend-discord/pkg/workflow"

	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclientmodels"
)

// Handler handles Discord interaction webhooks.
type Handler struct {
	verifier               *Verifier
	logger                 *slog.Logger
	linkHandler            *LinkHandler
	userTokenProvider      UserAccessTokenProvider
	roleSync               *rolesync.Service
	iamClient              *ags.IAMClient
	sessionClient          *ags.SessionClient
	discordClient          *RoleClient
	leaderboardClient      *ags.LeaderboardClient
	statisticsClient       *ags.StatisticsClient
	rankConfigGetter       func() *config.RankCloudSaveConfig
	matchConfigGetter      func() *config.MatchCloudSaveConfig
	gameLaunchConfigGetter func() *config.GameLaunchCloudSaveConfig
	partyConfigGetter      func() *config.PartyCloudSaveConfig
	partySessionOps        PartySessionOps
	partyUserResolver      func(ctx context.Context, discordUserID string) (string, error)
	partyCache             PartyCache
	partyVoiceMu           sync.RWMutex
	partyVoiceChannels     map[string]string // partyID -> voiceChannelID
	launchRedirectBaseURL  string
	clanService            ClanService
}

// UserAccessTokenProvider returns user-scoped AGS access tokens.
type UserAccessTokenProvider interface {
	GetAccessTokenForUser(ctx context.Context, userID string) (string, error)
}

// PartySessionOps handles party lifecycle operations with user-scoped auth.
type PartySessionOps interface {
	JoinUsersParty(ctx context.Context, actorUserID, targetUserID string) error
	LeaveOwnParty(ctx context.Context, actorUserID string) error
	KickFromOwnParty(
		ctx context.Context,
		actorUserID, targetUserID, guildID, targetDiscordID string,
	) (warning string, err error)
}

// PartyCache stores/retrieves party metadata used across command flows and restarts.
type PartyCache interface {
	SetPartyMetadata(ctx context.Context, partyID, guildID, voiceChannelID, leaderDiscordID string) error
	GetPartyVoiceChannelID(ctx context.Context, partyID string) (string, error)
}

type ClanService interface {
	CreateClan(ctx context.Context, requesterABUserID, accessToken, clanName string) (*clan.CreateResult, error)
	InviteMember(ctx context.Context, inviterABUserID, inviterAccessToken, inviteeABUserID string) (*clan.InviteResult, error)
	AcceptInvite(ctx context.Context, userABUserID, userDiscordID, userAccessToken string) (*clan.AcceptInviteResult, error)
	DeclineInvite(ctx context.Context, userABUserID, userAccessToken string) error
	RequestSync(ctx context.Context, requesterABUserID, requesterDiscordUserID, requesterAccessToken string) (*clan.RequestResult, error)
	ApproveSync(ctx context.Context, clanNameOrID string) (*clan.ApproveResult, error)
	RejectSync(ctx context.Context, clanNameOrID, reason string) error
	RevokeSync(ctx context.Context, clanNameOrID string) (*clan.RevokeResult, error)
}

// NewHandler creates a new Discord interaction handler.
func NewHandler(publicKeyHex string, logger *slog.Logger) (*Handler, error) {
	verifier, err := NewVerifier(publicKeyHex)
	if err != nil {
		return nil, err
	}

	return &Handler{
		verifier: verifier,
		logger:   logger,
	}, nil
}

// SetLinkHandler sets the link handler for the /link command.
func (h *Handler) SetLinkHandler(linkHandler *LinkHandler) {
	h.linkHandler = linkHandler
}

// SetUserTokenProvider sets reusable user token provider for user-scoped AGS API calls.
func (h *Handler) SetUserTokenProvider(provider UserAccessTokenProvider) {
	h.userTokenProvider = provider
}

// SetRoleSyncService sets the role sync service and IAM client for /sync-role.
func (h *Handler) SetRoleSyncService(roleSync *rolesync.Service, iamClient *ags.IAMClient) {
	h.roleSync = roleSync
	h.iamClient = iamClient
}

// SetVersusService sets the session client and Discord client for /versus.
func (h *Handler) SetVersusService(sessionClient *ags.SessionClient, discordClient *RoleClient) {
	h.sessionClient = sessionClient
	h.discordClient = discordClient
}

// SetRankService sets the leaderboard and statistics clients for /rank.
func (h *Handler) SetRankService(
	leaderboardClient *ags.LeaderboardClient,
	statisticsClient *ags.StatisticsClient,
	rankConfigGetter func() *config.RankCloudSaveConfig,
) {
	h.leaderboardClient = leaderboardClient
	h.statisticsClient = statisticsClient
	h.rankConfigGetter = rankConfigGetter
}

// SetMatchService sets the match config getter for /match.
func (h *Handler) SetMatchService(matchConfigGetter func() *config.MatchCloudSaveConfig) {
	h.matchConfigGetter = matchConfigGetter
}

// SetGameLaunchConfigGetter sets the game launch config getter.
func (h *Handler) SetGameLaunchConfigGetter(getter func() *config.GameLaunchCloudSaveConfig) {
	h.gameLaunchConfigGetter = getter
}

// SetLaunchRedirectBaseURL sets the base URL used for launch redirects.
func (h *Handler) SetLaunchRedirectBaseURL(baseURL string) {
	h.launchRedirectBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// SetPartyService sets the party config getter for party creation commands (/party create, /create-party).
func (h *Handler) SetPartyService(partyConfigGetter func() *config.PartyCloudSaveConfig) {
	h.partyConfigGetter = partyConfigGetter
}

// SetPartySessionOps sets reusable party session operations.
func (h *Handler) SetPartySessionOps(ops PartySessionOps) {
	h.partySessionOps = ops
}

// SetPartyCache sets CloudSave-backed party metadata cache.
func (h *Handler) SetPartyCache(cache PartyCache) {
	h.partyCache = cache
}

func (h *Handler) SetClanService(service ClanService) {
	h.clanService = service
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		h.logger.Warn("invalid method for Discord interaction", "method", r.Method)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("failed to read request body", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Get signature headers
	signature := r.Header.Get(HeaderSignature)
	timestamp := r.Header.Get(HeaderTimestamp)

	// Verify the signature
	if err := h.verifier.Verify(signature, timestamp, body); err != nil {
		h.logger.Warn("signature verification failed",
			"error", err,
			"hasSignature", signature != "",
			"hasTimestamp", timestamp != "",
		)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse the interaction
	var interaction Interaction
	if err := json.Unmarshal(body, &interaction); err != nil {
		h.logger.Error("failed to parse interaction", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Handle the interaction
	h.handleInteraction(r.Context(), w, &interaction)
}

// handleInteraction routes the interaction to the appropriate handler.
func (h *Handler) handleInteraction(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	h.logger.Info("received Discord interaction",
		"type", interaction.Type,
		"id", interaction.ID,
	)

	switch interaction.Type {
	case InteractionTypePing:
		h.handlePing(w)
	case InteractionTypeApplicationCommand:
		h.handleApplicationCommand(ctx, w, interaction)
	case InteractionTypeMessageComponent:
		h.handleComponentInteraction(ctx, w, interaction)
	default:
		h.logger.Warn("unhandled interaction type", "type", interaction.Type)
		http.Error(w, "Not Implemented", http.StatusNotImplemented)
	}
}

// handlePing responds to Discord's PING with a PONG.
func (h *Handler) handlePing(w http.ResponseWriter) {
	h.logger.Info("responding to PING with PONG")

	response := InteractionResponse{
		Type: InteractionResponseTypePong,
	}

	h.sendResponse(w, response)
}

const discordOptionTypeSubcommand = 1

// handleApplicationCommand handles slash commands.
func (h *Handler) handleApplicationCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if interaction.Data == nil {
		h.logger.Error("application command missing data")
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	commandName := interaction.Data.Name
	h.logger.Info("handling application command", "command", commandName)

	switch commandName {
	case "ping":
		h.handlePingCommand(w)
	case "link":
		h.handleLinkCommand(w, interaction)
	case "sync-role":
		h.handleSyncRoleCommand(ctx, w, interaction)
	case "versus":
		h.handleVersusCommand(ctx, w, interaction)
	case "rank":
		h.handleRankCommand(ctx, w, interaction)
	case "match":
		h.handleMatchCommand(ctx, w, interaction)
	case "party":
		h.handlePartyCommand(ctx, w, interaction)
	case "clan":
		h.handleClanCommand(ctx, w, interaction)
	case "create-party", "create_party", "createparty":
		// Backward compatibility while slash command registration migrates to /party create.
		h.handleCreatePartyCommand(ctx, w, interaction)
	default:
		h.logger.Warn("unknown command", "command", commandName)
		h.sendTextResponse(w, "Unknown command")
	}
}

func (h *Handler) handleClanCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.clanService == nil || h.iamClient == nil {
		h.sendEphemeralResponse(w, "Clan Discord sync is not configured. Please contact an administrator.")
		return
	}
	if interaction == nil || interaction.Data == nil || len(interaction.Data.Options) == 0 {
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /clan create|invite|accept|decline|request-discord-sync|approve-sync|reject-sync|revoke-sync.")
		return
	}

	subcommand := interaction.Data.Options[0]
	if subcommand.Type != discordOptionTypeSubcommand {
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /clan create|invite|accept|decline|request-discord-sync|approve-sync|reject-sync|revoke-sync.")
		return
	}

	switch subcommand.Name {
	case "create":
		h.handleClanCreateCommand(ctx, w, interaction)
	case "invite":
		h.handleClanInviteCommand(ctx, w, interaction)
	case "accept":
		h.handleClanAcceptCommand(ctx, w, interaction)
	case "decline":
		h.handleClanDeclineCommand(ctx, w, interaction)
	case "request-discord-sync":
		h.handleClanRequestSyncCommand(ctx, w, interaction)
	case "approve-sync":
		h.handleClanApproveSyncCommand(ctx, w, interaction)
	case "reject-sync":
		h.handleClanRejectSyncCommand(ctx, w, interaction)
	case "revoke-sync":
		h.handleClanRevokeSyncCommand(ctx, w, interaction)
	default:
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /clan create|invite|accept|decline|request-discord-sync|approve-sync|reject-sync|revoke-sync.")
	}
}

func (h *Handler) handleClanCreateCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.userTokenProvider == nil {
		h.sendEphemeralResponse(w, "Clan feature is not configured. Please contact an administrator.")
		return
	}

	discordUserID := extractDiscordUserID(interaction)
	if discordUserID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.sendEphemeralResponse(w, "Link your account first with `/link`.")
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, discordUserID, "Authorization required to create a clan. Please authorize and run /clan create again.")
			return
		}
		h.logger.Error("failed to get user access token for clan create", "error", err, "discord_user_id", discordUserID)
		h.sendEphemeralResponse(w, "Failed to create clan. Please try again.")
		return
	}

	clanName := optionString(clanSubcommandOptions(interaction, "create"), "name")
	if clanName == "" {
		h.sendEphemeralResponse(w, "Please provide a clan name.")
		return
	}

	result, err := h.clanService.CreateClan(ctx, *user.UserID, accessToken, clanName)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrAlreadyInClan):
			h.sendEphemeralResponse(w, "You are already in a clan. Leave first.")
		case errors.Is(err, clan.ErrClanNameTaken):
			h.sendEphemeralResponse(w, "That clan name is already taken.")
		default:
			h.logger.Error("failed to create clan", "error", err, "discord_user_id", discordUserID, "clan_name", clanName)
			h.sendEphemeralResponse(w, "Failed to create clan. Please try again.")
		}
		return
	}

	displayName := clanName
	if result != nil && strings.TrimSpace(result.GroupName) != "" {
		displayName = strings.TrimSpace(result.GroupName)
	}
	h.sendEphemeralResponse(w, fmt.Sprintf(
		"Clan **%s** created. Want a Discord role for your clan? Use `/clan request-discord-sync`.",
		displayName,
	))
}

func (h *Handler) handleClanInviteCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.userTokenProvider == nil || h.discordClient == nil {
		h.sendEphemeralResponse(w, "Clan feature is not configured. Please contact an administrator.")
		return
	}

	inviterDiscordID := extractDiscordUserID(interaction)
	if inviterDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	targetDiscordID, ok := clanTargetDiscordUserID(interaction, "invite")
	if !ok {
		h.sendEphemeralResponse(w, "Please mention a user to invite.")
		return
	}
	if inviterDiscordID == targetDiscordID {
		h.sendEphemeralResponse(w, "You cannot invite yourself.")
		return
	}

	inviterUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", inviterDiscordID)
	if err != nil || inviterUser == nil || inviterUser.UserID == nil || *inviterUser.UserID == "" {
		h.sendEphemeralResponse(w, "Link your account first with `/link`.")
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *inviterUser.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, inviterDiscordID, "Authorization required to invite clan members. Please authorize and run /clan invite again.")
			return
		}
		h.logger.Error("failed to get user access token for clan invite", "error", err, "discord_user_id", inviterDiscordID)
		h.sendEphemeralResponse(w, "Failed to send invite. Please try again.")
		return
	}

	targetUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", targetDiscordID)
	if err != nil || targetUser == nil || targetUser.UserID == nil || *targetUser.UserID == "" {
		h.sendEphemeralResponse(w, fmt.Sprintf(
			"<@%s> needs to link their account with `/link`, then run `/clan accept`.",
			targetDiscordID,
		))
		return
	}

	_, err = h.clanService.InviteMember(ctx, *inviterUser.UserID, accessToken, *targetUser.UserID)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrNotLeaderOrAdmin):
			h.sendEphemeralResponse(w, "Only clan leaders and admins can invite.")
		case errors.Is(err, clan.ErrInviteeAlreadyInClan):
			h.sendEphemeralResponse(w, fmt.Sprintf("<@%s> is already in a clan.", targetDiscordID))
		case errors.Is(err, clan.ErrInviteAlreadyExists):
			h.sendEphemeralResponse(w, fmt.Sprintf("An invite for <@%s> already exists.", targetDiscordID))
		default:
			h.logger.Error("failed to invite clan member",
				"error", err,
				"inviter_discord_id", inviterDiscordID,
				"invitee_discord_id", targetDiscordID,
			)
			h.sendEphemeralResponse(w, "Failed to send invite. Please try again.")
		}
		return
	}

	h.sendEphemeralResponse(w, fmt.Sprintf("Invite sent to <@%s>.", targetDiscordID))

	go func() {
		dmCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if dmErr := h.sendClanInviteDM(dmCtx, inviterDiscordID, targetDiscordID); dmErr != nil {
			h.logger.Error("failed to send clan invite DM",
				"error", dmErr,
				"inviter_discord_id", inviterDiscordID,
				"invitee_discord_id", targetDiscordID,
			)
		}
	}()
}

func (h *Handler) handleClanAcceptCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.userTokenProvider == nil {
		h.sendEphemeralResponse(w, "Clan feature is not configured. Please contact an administrator.")
		return
	}

	discordUserID := extractDiscordUserID(interaction)
	if discordUserID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.sendEphemeralResponse(w, "Link your account first with `/link`.")
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, discordUserID, "Authorization required to accept clan invites. Please authorize and run /clan accept again.")
			return
		}
		h.logger.Error("failed to get user access token for clan accept", "error", err, "discord_user_id", discordUserID)
		h.sendEphemeralResponse(w, "Action failed. Please try again.")
		return
	}

	result, err := h.clanService.AcceptInvite(ctx, *user.UserID, discordUserID, accessToken)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrNoPendingInvite):
			h.sendEphemeralResponse(w, "You have no pending clan invite.")
		case errors.Is(err, clan.ErrAlreadyInClan):
			h.sendEphemeralResponse(w, "Leave your current clan before accepting.")
		default:
			h.logger.Error("failed to accept clan invite", "error", err, "discord_user_id", discordUserID)
			h.sendEphemeralResponse(w, "Action failed. Please try again.")
		}
		return
	}

	groupName := "your clan"
	if result != nil && strings.TrimSpace(result.GroupName) != "" {
		groupName = strings.TrimSpace(result.GroupName)
	}
	h.sendEphemeralResponse(w, fmt.Sprintf("You've joined clan **%s**!", groupName))
}

func (h *Handler) handleClanDeclineCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.userTokenProvider == nil {
		h.sendEphemeralResponse(w, "Clan feature is not configured. Please contact an administrator.")
		return
	}

	discordUserID := extractDiscordUserID(interaction)
	if discordUserID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.sendEphemeralResponse(w, "Link your account first with `/link`.")
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, discordUserID, "Authorization required to decline clan invites. Please authorize and run /clan decline again.")
			return
		}
		h.logger.Error("failed to get user access token for clan decline", "error", err, "discord_user_id", discordUserID)
		h.sendEphemeralResponse(w, "Action failed. Please try again.")
		return
	}

	if err = h.clanService.DeclineInvite(ctx, *user.UserID, accessToken); err != nil {
		switch {
		case errors.Is(err, clan.ErrNoPendingInvite):
			h.sendEphemeralResponse(w, "You have no pending clan invite.")
		default:
			h.logger.Error("failed to decline clan invite", "error", err, "discord_user_id", discordUserID)
			h.sendEphemeralResponse(w, "Action failed. Please try again.")
		}
		return
	}

	h.sendEphemeralResponse(w, "Invite declined.")
}

func (h *Handler) handleClanRequestSyncCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.userTokenProvider == nil {
		h.sendEphemeralResponse(w, "Clan feature is not configured. Please contact an administrator.")
		return
	}

	if interaction == nil || strings.TrimSpace(interaction.ApplicationID) == "" || strings.TrimSpace(interaction.Token) == "" {
		h.sendEphemeralResponse(w, "Failed to create sync request. Please try again later.")
		return
	}

	h.sendDeferredEphemeralResponse(w)

	interactionCopy := *interaction
	go func() {
		asyncCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		h.completeClanRequestSync(asyncCtx, &interactionCopy)
	}()
}

func (h *Handler) completeClanRequestSync(ctx context.Context, interaction *Interaction) {
	discordUserID := extractDiscordUserID(interaction)
	if discordUserID == "" {
		h.updateDeferredInteractionResponse(ctx, interaction, "Could not determine your Discord user ID.", nil)
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.updateDeferredInteractionResponse(ctx, interaction, "Could not find a linked game account. Please link your account first.", nil)
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			if h.linkHandler == nil {
				h.updateDeferredInteractionResponse(ctx, interaction, "Authorization required. Use /link first, then retry.", nil)
				return
			}

			oauthURL := h.linkHandler.GenerateOAuthURL(discordUserID)
			h.updateDeferredInteractionResponse(
				ctx,
				interaction,
				"Authorization required to request clan Discord sync. Please authorize and run /clan request-discord-sync again.",
				[]Component{
					{
						Type: ComponentTypeActionRow,
						Components: []Component{
							{
								Type:  ComponentTypeButton,
								Style: ButtonStyleLink,
								Label: "Authorize",
								URL:   oauthURL,
							},
						},
					},
				},
			)
			return
		}

		h.logger.Error("failed to get user access token for clan request sync", "error", err, "discord_user_id", discordUserID)
		h.updateDeferredInteractionResponse(ctx, interaction, "Failed to create sync request. Please try again later.", nil)
		return
	}

	result, err := h.clanService.RequestSync(ctx, *user.UserID, discordUserID, accessToken)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrUserNotInClan):
			h.updateDeferredInteractionResponse(ctx, interaction, "You must be a member of a clan to request Discord sync.", nil)
		case errors.Is(err, clan.ErrRequestAlreadyOpen):
			h.updateDeferredInteractionResponse(ctx, interaction, "Your clan already has a pending Discord sync request.", nil)
		case errors.Is(err, clan.ErrSyncAlreadyActive):
			h.updateDeferredInteractionResponse(ctx, interaction, "Your clan already has active Discord sync.", nil)
		default:
			h.logger.Error("failed to request clan discord sync", "error", err, "discord_user_id", discordUserID)
			h.updateDeferredInteractionResponse(ctx, interaction, "Failed to create sync request. Please try again later.", nil)
		}
		return
	}

	groupName := ""
	groupID := ""
	if result != nil {
		groupName = strings.TrimSpace(result.GroupName)
		groupID = strings.TrimSpace(result.GroupID)
	}
	if groupName == "" {
		groupName = "your clan"
	}

	var message string
	if result != nil && result.AdminNotified {
		if strings.TrimSpace(result.AdminChannelID) != "" {
			message = fmt.Sprintf(
				"Discord sync request submitted for %s (`%s`). Admins have been notified in <#%s>.",
				groupName,
				groupID,
				strings.TrimSpace(result.AdminChannelID),
			)
		} else {
			message = fmt.Sprintf("Discord sync request submitted for %s (`%s`). Admins have been notified.", groupName, groupID)
		}
	} else {
		message = fmt.Sprintf(
			"Discord sync request submitted for %s (`%s`). Request saved, but admin notification was not sent. Please contact an admin directly.",
			groupName,
			groupID,
		)
	}
	h.updateDeferredInteractionResponse(ctx, interaction, message, nil)
}

func (h *Handler) handleClanApproveSyncCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if !hasClanAdminPermission(interaction) {
		h.sendEphemeralResponse(w, "You need admin permissions to approve clan sync requests.")
		return
	}

	clanRef := optionString(clanSubcommandOptions(interaction, "approve-sync"), "clan")
	if clanRef == "" {
		h.sendEphemeralResponse(w, "Please provide a clan name or ID.")
		return
	}

	result, err := h.clanService.ApproveSync(ctx, clanRef)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrRoleBudgetFull):
			h.sendEphemeralResponse(w, clan.ErrRoleBudgetFull.Error())
		case errors.Is(err, clan.ErrNoPendingRequest):
			h.sendEphemeralResponse(w, "No pending sync request was found for that clan.")
		case errors.Is(err, clan.ErrClanNotFound):
			h.sendEphemeralResponse(w, "Clan not found.")
		case errors.Is(err, clan.ErrSyncAlreadyActive):
			h.sendEphemeralResponse(w, "Clan already has active Discord sync.")
		default:
			h.logger.Error("failed to approve clan sync", "error", err, "clan_ref", clanRef)
			h.sendEphemeralResponse(w, "Failed to approve clan sync request. Please try again later.")
		}
		return
	}

	h.sendEphemeralResponse(w, fmt.Sprintf(
		"Approved Discord sync for %s (`%s`). Role <@&%s> assigned to %d linked members.",
		result.GroupName, result.GroupID, result.RoleID, result.AssignedMember,
	))
}

func (h *Handler) handleClanRejectSyncCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if !hasClanAdminPermission(interaction) {
		h.sendEphemeralResponse(w, "You need admin permissions to reject clan sync requests.")
		return
	}

	options := clanSubcommandOptions(interaction, "reject-sync")
	clanRef := optionString(options, "clan")
	if clanRef == "" {
		h.sendEphemeralResponse(w, "Please provide a clan name or ID.")
		return
	}
	reason := optionString(options, "reason")

	if err := h.clanService.RejectSync(ctx, clanRef, reason); err != nil {
		switch {
		case errors.Is(err, clan.ErrNoPendingRequest):
			h.sendEphemeralResponse(w, "No pending sync request was found for that clan.")
		case errors.Is(err, clan.ErrClanNotFound):
			h.sendEphemeralResponse(w, "Clan not found.")
		default:
			h.logger.Error("failed to reject clan sync", "error", err, "clan_ref", clanRef)
			h.sendEphemeralResponse(w, "Failed to reject clan sync request. Please try again later.")
		}
		return
	}

	h.sendEphemeralResponse(w, "Clan sync request rejected.")
}

func (h *Handler) handleClanRevokeSyncCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if !hasClanAdminPermission(interaction) {
		h.sendEphemeralResponse(w, "You need admin permissions to revoke clan sync.")
		return
	}

	clanRef := optionString(clanSubcommandOptions(interaction, "revoke-sync"), "clan")
	if clanRef == "" {
		h.sendEphemeralResponse(w, "Please provide a clan name or ID.")
		return
	}

	result, err := h.clanService.RevokeSync(ctx, clanRef)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrSyncNotActive):
			h.sendEphemeralResponse(w, "Clan does not have active Discord sync.")
		case errors.Is(err, clan.ErrClanNotFound):
			h.sendEphemeralResponse(w, "Clan not found.")
		default:
			h.logger.Error("failed to revoke clan sync", "error", err, "clan_ref", clanRef)
			h.sendEphemeralResponse(w, "Failed to revoke clan sync. Please try again later.")
		}
		return
	}

	h.sendEphemeralResponse(w, fmt.Sprintf(
		"Revoked Discord sync for clan `%s` and removed role <@&%s>.",
		result.GroupID,
		result.RoleID,
	))
}

// handlePartyCommand handles the /party command and routes supported subcommands.
func (h *Handler) handlePartyCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if interaction == nil || interaction.Data == nil || len(interaction.Data.Options) == 0 {
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /party create|join|leave|kick|invite.")
		return
	}

	subcommand := interaction.Data.Options[0]
	if subcommand.Type != discordOptionTypeSubcommand {
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /party create|join|leave|kick|invite.")
		return
	}

	switch subcommand.Name {
	case "create":
		h.handleCreatePartyCommand(ctx, w, interaction)
	case "join":
		h.handlePartyJoinCommand(ctx, w, interaction)
	case "leave":
		h.handlePartyLeaveCommand(ctx, w, interaction)
	case "kick":
		h.handlePartyKickCommand(ctx, w, interaction)
	case "invite":
		h.handlePartyInviteCommand(ctx, w, interaction)
	default:
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /party create|join|leave|kick|invite.")
	}
}

// handlePingCommand handles the /ping slash command.
func (h *Handler) handlePingCommand(w http.ResponseWriter) {
	h.sendTextResponse(w, "Pong! \U0001F3D3") // Unicode for ping pong paddle emoji
}

// handleLinkCommand handles the /link slash command.
func (h *Handler) handleLinkCommand(w http.ResponseWriter, interaction *Interaction) {
	if h.linkHandler == nil {
		h.logger.Error("link handler not configured")
		h.sendEphemeralResponse(w, "Account linking is not configured. Please contact an administrator.")
		return
	}

	// Get the user ID from the interaction
	var userID string
	if interaction.Member != nil && interaction.Member.User != nil {
		userID = interaction.Member.User.ID
	} else if interaction.User != nil {
		userID = interaction.User.ID
	}

	if userID == "" {
		h.logger.Error("could not determine user ID from interaction")
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	// Generate the OAuth URL
	oauthURL := h.linkHandler.GenerateOAuthURL(userID)

	h.logger.Info("generated OAuth URL for link command", "user_id", userID)

	// Send ephemeral message with link button
	response := InteractionResponse{
		Type: InteractionResponseTypeChannelMessageWithSource,
		Data: &InteractionResponseData{
			Content: "Click the button below to link your Discord account to your game account:",
			Flags:   MessageFlagEphemeral,
			Components: []Component{
				{
					Type: ComponentTypeActionRow,
					Components: []Component{
						{
							Type:  ComponentTypeButton,
							Style: ButtonStyleLink,
							Label: "Link Account",
							URL:   oauthURL,
						},
					},
				},
			},
		},
	}

	h.sendResponse(w, response)
}

func (h *Handler) handleSyncRoleCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.roleSync == nil || h.iamClient == nil {
		h.logger.Error("role sync not configured")
		h.sendEphemeralResponse(w, "Role sync is not configured. Please contact an administrator.")
		return
	}

	discordUserID := extractDiscordUserID(interaction)
	if discordUserID == "" {
		h.logger.Error("could not determine user ID from interaction")
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil {
		h.logger.Error("failed to resolve AGS user by Discord ID", "error", err, "discord_id", discordUserID)
		h.sendEphemeralResponse(w, "Could not find a linked game account. Please link your account first.")
		return
	}
	if user == nil || user.UserID == nil || *user.UserID == "" {
		h.logger.Error("linked user missing user ID", "discord_id", discordUserID)
		h.sendEphemeralResponse(w, "Could not find a linked game account. Please link your account first.")
		return
	}

	result, err := h.roleSync.SyncUserRoles(ctx, *user.UserID, discordUserID)
	if err != nil {
		h.logger.Error("role sync failed", "error", err, "user_id", user.UserID, "discord_id", discordUserID)
		h.sendEphemeralResponse(w, "Role sync failed. Please try again later.")
		return
	}

	if len(result.Added) == 0 && len(result.Removed) == 0 {
		h.sendEphemeralResponse(w, "Your roles are already in sync.")
		return
	}

	message := "Roles synced successfully."
	if len(result.Added) > 0 || len(result.Removed) > 0 {
		message = "Roles synced. Added: " + intToString(len(result.Added)) + ", Removed: " + intToString(len(result.Removed)) + "."
	}

	h.sendEphemeralResponse(w, message)
}

// handleVersusCommand handles the /versus slash command.
func (h *Handler) handleVersusCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.sessionClient == nil || h.discordClient == nil || h.iamClient == nil || h.matchConfigGetter == nil {
		h.logger.Error("versus dependencies not configured")
		h.sendEphemeralResponse(w, "1v1 challenges are not configured. Please contact an administrator.")
		return
	}

	// Validate versus session configuration is set
	matchConfig := h.matchConfigGetter()
	if matchConfig == nil || matchConfig.VersusConfigurationName == "" {
		h.sendEphemeralResponse(w, "Versus session configuration is not set up. Please contact an administrator.")
		return
	}

	inviterID := extractDiscordUserID(interaction)
	if inviterID == "" {
		h.logger.Error("could not determine inviter user ID")
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	// Extract opponent from command options (type 6 = USER, value is a user ID string)
	if len(interaction.Data.Options) == 0 {
		h.sendEphemeralResponse(w, "Please mention a user to challenge.")
		return
	}

	opponentID, ok := interaction.Data.Options[0].Value.(string)
	if !ok || opponentID == "" {
		h.sendEphemeralResponse(w, "Invalid opponent. Please mention a valid user.")
		return
	}

	// Prevent self-challenge
	if inviterID == opponentID {
		h.sendEphemeralResponse(w, "You cannot challenge yourself!")
		return
	}

	// Validate both users have linked AGS accounts
	inviterUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", inviterID)
	if err != nil || inviterUser == nil || inviterUser.UserID == nil || *inviterUser.UserID == "" {
		h.logger.Error("inviter not linked", "error", err, "discord_id", inviterID)
		h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		return
	}

	opponentUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", opponentID)
	if err != nil || opponentUser == nil || opponentUser.UserID == nil || *opponentUser.UserID == "" {
		h.logger.Error("opponent not linked", "error", err, "discord_id", opponentID)
		h.sendEphemeralResponse(w, "Your opponent's account is not linked. They need to use /link first.")
		return
	}

	// Respond with a public message so others can see the challenge
	h.sendTextResponse(w, fmt.Sprintf("<@%s> challenged <@%s> to a 1v1 match!", inviterID, opponentID))

	// Send DM to opponent asynchronously, encoding the channel ID for public follow-up
	channelID := interaction.ChannelID
	go func() {
		dmCtx := context.Background()
		if err := h.sendVersusChallengeDM(dmCtx, inviterID, opponentID, channelID); err != nil {
			h.logger.Error("failed to send versus challenge DM",
				"error", err,
				"inviter", inviterID,
				"opponent", opponentID,
			)
		}
	}()
}

// sendVersusChallengeDM sends a DM to the opponent with Accept/Decline buttons.
// The guildChannelID is encoded in the custom_id so the response can be posted publicly.
func (h *Handler) sendVersusChallengeDM(ctx context.Context, inviterID, opponentID, guildChannelID string) error {
	dmChannelID, err := h.discordClient.CreateDMChannel(ctx, opponentID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}

	content := fmt.Sprintf("<@%s> challenged you to a 1v1 match!", inviterID)
	components := []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: fmt.Sprintf("versus_accept:%s:%s:%s", inviterID, opponentID, guildChannelID),
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: fmt.Sprintf("versus_decline:%s:%s:%s", inviterID, opponentID, guildChannelID),
				},
			},
		},
	}

	return h.discordClient.SendMessage(ctx, dmChannelID, content, components)
}

// handleComponentInteraction handles message component interactions (button clicks).
func (h *Handler) handleComponentInteraction(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if interaction.Data == nil {
		h.logger.Error("component interaction missing data")
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	customID := interaction.Data.CustomID
	h.logger.Info("handling component interaction", "custom_id", customID)

	switch {
	case strings.HasPrefix(customID, "versus_accept:"):
		h.handleVersusAccept(ctx, w, interaction, customID)
	case strings.HasPrefix(customID, "versus_decline:"):
		h.handleVersusDecline(ctx, w, interaction, customID)
	case strings.HasPrefix(customID, "party_accept:"):
		h.handlePartyAccept(ctx, w, interaction, customID)
	case strings.HasPrefix(customID, "party_decline:"):
		h.handlePartyDecline(ctx, w, interaction, customID)
	case strings.HasPrefix(customID, "clan_invite_accept:"):
		h.handleClanInviteAccept(ctx, w, interaction, customID)
	case strings.HasPrefix(customID, "clan_invite_decline:"):
		h.handleClanInviteDecline(ctx, w, interaction, customID)
	default:
		h.logger.Warn("unknown component custom_id", "custom_id", customID)
		http.Error(w, "Not Implemented", http.StatusNotImplemented)
	}
}

// parseVersusCustomID extracts inviterID, invitedID, and guildChannelID from a versus custom_id.
// Format: "versus_accept:<inviterID>:<invitedID>:<guildChannelID>"
func parseVersusCustomID(customID string) (inviterID, invitedID, guildChannelID string, ok bool) {
	// Split on ":" — expect exactly 4 parts: prefix, inviterID, invitedID, guildChannelID
	parts := strings.SplitN(customID, ":", 4)
	if len(parts) != 4 {
		return "", "", "", false
	}
	return parts[1], parts[2], parts[3], true
}

// parsePartyAcceptCustomID extracts fields from a party_accept custom_id.
// Format: "party_accept:<partyID>:<joinCode>:<guildID>:<voiceChannelID>"
func parsePartyAcceptCustomID(customID string) (partyID, joinCode, guildID, voiceChannelID string, ok bool) {
	parts := strings.SplitN(customID, ":", 5)
	if len(parts) != 5 {
		return "", "", "", "", false
	}
	return parts[1], parts[2], parts[3], parts[4], true
}

// parsePartyDeclineCustomID extracts fields from a party_decline custom_id.
// Format: "party_decline:<partyID>:<inviteeDiscordID>"
func parsePartyDeclineCustomID(customID string) (partyID, inviteeDiscordID string, ok bool) {
	parts := strings.SplitN(customID, ":", 3)
	if len(parts) != 3 {
		return "", "", false
	}
	return parts[1], parts[2], true
}

func parseClanInviteAcceptCustomID(customID string) (inviteeDiscordID string, ok bool) {
	parts := strings.SplitN(customID, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

func parseClanInviteDeclineCustomID(customID string) (inviteeDiscordID string, ok bool) {
	parts := strings.SplitN(customID, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

// handleVersusAccept handles the Accept button click for a versus challenge.
func (h *Handler) handleVersusAccept(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	inviterID, invitedID, guildChannelID, ok := parseVersusCustomID(customID)
	if !ok {
		h.logger.Error("invalid versus custom_id", "custom_id", customID)
		h.sendComponentUpdateResponse(w, "Invalid challenge data.", nil)
		return
	}

	// Validate the clicker is the invited user
	clickerID := extractDiscordUserID(interaction)
	if clickerID != invitedID {
		h.logger.Warn("wrong user clicked versus button",
			"clicker", clickerID,
			"expected", invitedID,
		)
		h.sendComponentUpdateResponse(w, "This challenge is not for you.", nil)
		return
	}

	// Get versus config from CloudSave
	matchConfig := h.matchConfigGetter()
	if matchConfig == nil || matchConfig.VersusConfigurationName == "" {
		h.logger.Error("versus session configuration not set")
		h.sendComponentUpdateResponse(w, "Versus session configuration is not set up.", nil)
		return
	}

	// Look up both users' AGS IDs
	inviterUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", inviterID)
	if err != nil || inviterUser == nil || inviterUser.UserID == nil {
		h.logger.Error("failed to resolve inviter AGS user", "error", err)
		h.sendComponentUpdateResponse(w, "Failed to resolve the challenger's game account.", nil)
		return
	}

	invitedUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", invitedID)
	if err != nil || invitedUser == nil || invitedUser.UserID == nil {
		h.logger.Error("failed to resolve invited AGS user", "error", err)
		h.sendComponentUpdateResponse(w, "Failed to resolve your game account.", nil)
		return
	}

	// Create AGS game session
	sessionResp, err := h.sessionClient.CreateVersusSession(ctx, matchConfig.VersusConfigurationName, []string{*inviterUser.UserID, *invitedUser.UserID})
	if err != nil {
		h.logger.Error("failed to create versus session", "error", err)
		h.sendComponentUpdateResponse(w, "Failed to create the match session. Please try again later.", nil)
		return
	}

	h.logger.Info("versus session created",
		"session_id", sessionResp.ID,
		"inviter", inviterID,
		"invited", invitedID,
	)

	// Update the DM message: show confirmation with disabled buttons and optionally Launch Game button
	dmText := fmt.Sprintf("<@%s> challenged you to a 1v1 match! — **Accepted**", inviterID)
	updatedComponents := disabledVersusButtons(customID)
	// Add Launch Game buttons if enabled
	if launchComponents := h.launchGameComponents(); len(launchComponents) > 0 {
		updatedComponents = append(updatedComponents, launchComponents...)
	}
	h.sendComponentUpdateResponse(w, dmText, updatedComponents)

	// Post the result to the guild channel and notify inviter via DM with Launch Game button
	go func() {
		bgCtx := context.Background()

		channelMsg := fmt.Sprintf("<@%s> accepted the 1v1 challenge from <@%s>! Match created — open your game to join.", invitedID, inviterID)
		if err := h.discordClient.SendMessage(bgCtx, guildChannelID, channelMsg, nil); err != nil {
			h.logger.Error("failed to post accept to guild channel", "error", err, "channel", guildChannelID)
		}

		// Send DM to inviter with Launch Game button
		if err := h.sendDMWithLaunchButton(bgCtx, inviterID, fmt.Sprintf("<@%s> accepted your challenge! Open your game to join.", invitedID)); err != nil {
			h.logger.Error("failed to notify inviter of acceptance", "error", err, "inviter", inviterID)
		}
	}()
}

// handleVersusDecline handles the Decline button click for a versus challenge.
func (h *Handler) handleVersusDecline(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	inviterID, invitedID, guildChannelID, ok := parseVersusCustomID(customID)
	if !ok {
		h.logger.Error("invalid versus custom_id", "custom_id", customID)
		h.sendComponentUpdateResponse(w, "Invalid challenge data.", nil)
		return
	}

	// Validate the clicker is the invited user
	clickerID := extractDiscordUserID(interaction)
	if clickerID != invitedID {
		h.logger.Warn("wrong user clicked versus decline button",
			"clicker", clickerID,
			"expected", invitedID,
		)
		h.sendComponentUpdateResponse(w, "This challenge is not for you.", nil)
		return
	}

	// Update the DM message with disabled buttons
	dmText := fmt.Sprintf("<@%s> challenged you to a 1v1 match! — **Declined**", inviterID)
	h.sendComponentUpdateResponse(w, dmText, disabledVersusButtons(customID))

	// Post the result to the guild channel and notify inviter via DM
	go func() {
		bgCtx := context.Background()

		channelMsg := fmt.Sprintf("<@%s> declined the 1v1 challenge from <@%s>.", invitedID, inviterID)
		if err := h.discordClient.SendMessage(bgCtx, guildChannelID, channelMsg, nil); err != nil {
			h.logger.Error("failed to post decline to guild channel", "error", err, "channel", guildChannelID)
		}

		if err := h.sendDMToUser(bgCtx, inviterID, fmt.Sprintf("<@%s> declined your challenge.", invitedID)); err != nil {
			h.logger.Error("failed to notify inviter of decline", "error", err, "inviter", inviterID)
		}
	}()
}

// handlePartyAccept handles the Accept button click for a party invitation.
func (h *Handler) handlePartyAccept(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	if h.sessionClient == nil || h.iamClient == nil || h.discordClient == nil {
		h.logger.Error("party accept dependencies not configured")
		h.sendComponentUpdateResponse(w, "Party feature is not configured.", nil)
		return
	}

	partyID, joinCode, guildID, voiceChannelID, ok := parsePartyAcceptCustomID(customID)
	if !ok {
		h.logger.Error("invalid party_accept custom_id", "custom_id", customID)
		h.sendComponentUpdateResponse(w, "Invalid party invitation data.", nil)
		return
	}

	clickerID := extractDiscordUserID(interaction)
	if clickerID == "" {
		h.sendComponentUpdateResponse(w, "Could not determine your Discord user ID.", nil)
		return
	}

	clickerUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", clickerID)
	if err != nil || clickerUser == nil || clickerUser.UserID == nil {
		h.logger.Error("failed to resolve party accepter AGS user", "error", err)
		h.sendComponentUpdateResponse(w, "Failed to resolve your game account. Make sure you've used /link.", nil)
		return
	}

	if h.userTokenProvider == nil {
		h.logger.Error("user token provider not configured")
		h.sendComponentUpdateResponse(w, "User token provider is not configured. Please contact an administrator.", nil)
		return
	}

	voiceChannelID = normalizeVoiceChannelID(voiceChannelID)
	if voiceChannelID == "" {
		voiceChannelID = h.resolvePartyVoiceChannelID(ctx, partyID)
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *clickerUser.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendPartyOAuthBootstrapResponse(w, clickerID, partyID, joinCode, guildID, voiceChannelID)
			return
		}
		h.logger.Error("failed to get user access token for party join", "error", err, "ags_id", *clickerUser.UserID)
		h.sendComponentUpdateResponse(w, "Failed to authorize your account. Please try again.", nil)
		return
	}

	if _, err = h.sessionClient.JoinPartyByCodeAsUser(ctx, joinCode, accessToken); err != nil {
		h.logger.Error("failed to join party by code", "error", err, "party_id", partyID)
		h.sendComponentUpdateResponse(w, "Failed to join the party. It may no longer be available.", nil)
		return
	}

	h.logger.Info("user joined party",
		"party_id", partyID,
		"discord_id", clickerID,
		"ags_id", *clickerUser.UserID,
	)

	successMessage := "You joined the party!"
	if voiceChannelID != "" {
		successMessage = fmt.Sprintf("You joined the party! Join voice: <#%s>", voiceChannelID)
	}
	h.sendComponentUpdateResponse(w, successMessage, disabledPartyButtons(customID))

	go func() {
		bgCtx := context.Background()
		if voiceChannelID != "" {
			if err := h.discordClient.MoveUserToVoiceChannel(bgCtx, guildID, clickerID, voiceChannelID); err != nil {
				if isUserNotConnectedToVoiceError(err) {
					h.logger.Info("accepted user is not connected to voice; sending manual-join reminder",
						"discord_id", clickerID,
						"voice_channel_id", voiceChannelID,
					)
					if dmErr := h.sendDMToUser(
						bgCtx,
						clickerID,
						fmt.Sprintf("You joined the party. Please join voice channel <#%s> manually.", voiceChannelID),
					); dmErr != nil {
						h.logger.Warn("failed to send manual voice-join reminder DM", "error", dmErr, "discord_id", clickerID)
					}
					return
				}
				h.logger.Warn("could not move accepted user to voice channel", "error", err)
			}
		}
	}()
}

// handlePartyDecline handles the Decline button click for a party invitation.
func (h *Handler) handlePartyDecline(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	_, inviteeDiscordID, ok := parsePartyDeclineCustomID(customID)
	if !ok {
		h.logger.Error("invalid party_decline custom_id", "custom_id", customID)
		h.sendComponentUpdateResponse(w, "Invalid party invitation data.", nil)
		return
	}

	clickerID := extractDiscordUserID(interaction)
	if clickerID != inviteeDiscordID {
		h.sendComponentUpdateResponse(w, "This invitation is not for you.", nil)
		return
	}

	h.sendComponentUpdateResponse(w, "You declined the party invitation.", disabledPartyButtons(customID))
}

func (h *Handler) handleClanInviteAccept(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	if h.clanService == nil || h.iamClient == nil || h.userTokenProvider == nil {
		h.sendComponentUpdateResponse(w, "Clan feature is not configured.", nil)
		return
	}

	inviteeDiscordID, ok := parseClanInviteAcceptCustomID(customID)
	if !ok {
		h.sendComponentUpdateResponse(w, "Invalid clan invitation data.", nil)
		return
	}

	clickerID := extractDiscordUserID(interaction)
	if clickerID != inviteeDiscordID {
		h.sendComponentUpdateResponse(w, "This invitation is not for you.", nil)
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", clickerID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.sendComponentUpdateResponse(w, "Link your account first with `/link`.", disabledClanInviteButtons(customID))
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendComponentUpdateResponse(w, "Authorization required. Use `/link`, then run `/clan accept`.", disabledClanInviteButtons(customID))
			return
		}
		h.logger.Error("failed to get user access token for clan invite accept", "error", err, "discord_user_id", clickerID)
		h.sendComponentUpdateResponse(w, "Action failed. Please try again.", disabledClanInviteButtons(customID))
		return
	}

	result, err := h.clanService.AcceptInvite(ctx, *user.UserID, clickerID, accessToken)
	if err != nil {
		switch {
		case errors.Is(err, clan.ErrNoPendingInvite):
			h.sendComponentUpdateResponse(w, "You have no pending clan invite.", disabledClanInviteButtons(customID))
		case errors.Is(err, clan.ErrAlreadyInClan):
			h.sendComponentUpdateResponse(w, "Leave your current clan before accepting.", disabledClanInviteButtons(customID))
		default:
			h.logger.Error("failed to accept clan invite from DM", "error", err, "discord_user_id", clickerID)
			h.sendComponentUpdateResponse(w, "Action failed. Please try again.", disabledClanInviteButtons(customID))
		}
		return
	}

	groupName := "your clan"
	if result != nil && strings.TrimSpace(result.GroupName) != "" {
		groupName = strings.TrimSpace(result.GroupName)
	}
	h.sendComponentUpdateResponse(w, fmt.Sprintf("You've joined clan **%s**!", groupName), disabledClanInviteButtons(customID))
}

func (h *Handler) handleClanInviteDecline(ctx context.Context, w http.ResponseWriter, interaction *Interaction, customID string) {
	if h.clanService == nil || h.iamClient == nil || h.userTokenProvider == nil {
		h.sendComponentUpdateResponse(w, "Clan feature is not configured.", nil)
		return
	}

	inviteeDiscordID, ok := parseClanInviteDeclineCustomID(customID)
	if !ok {
		h.sendComponentUpdateResponse(w, "Invalid clan invitation data.", nil)
		return
	}

	clickerID := extractDiscordUserID(interaction)
	if clickerID != inviteeDiscordID {
		h.sendComponentUpdateResponse(w, "This invitation is not for you.", nil)
		return
	}

	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", clickerID)
	if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
		h.sendComponentUpdateResponse(w, "Link your account first with `/link`.", disabledClanInviteButtons(customID))
		return
	}

	accessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, *user.UserID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendComponentUpdateResponse(w, "Authorization required. Use `/link`, then run `/clan decline`.", disabledClanInviteButtons(customID))
			return
		}
		h.logger.Error("failed to get user access token for clan invite decline", "error", err, "discord_user_id", clickerID)
		h.sendComponentUpdateResponse(w, "Action failed. Please try again.", disabledClanInviteButtons(customID))
		return
	}

	if err = h.clanService.DeclineInvite(ctx, *user.UserID, accessToken); err != nil {
		if errors.Is(err, clan.ErrNoPendingInvite) {
			h.sendComponentUpdateResponse(w, "You have no pending clan invite.", disabledClanInviteButtons(customID))
			return
		}
		h.logger.Error("failed to decline clan invite from DM", "error", err, "discord_user_id", clickerID)
		h.sendComponentUpdateResponse(w, "Action failed. Please try again.", disabledClanInviteButtons(customID))
		return
	}

	h.sendComponentUpdateResponse(w, "Invite declined.", disabledClanInviteButtons(customID))
}

func (h *Handler) sendPartyOAuthBootstrapResponse(
	w http.ResponseWriter,
	discordUserID, partyID, joinCode, guildID, voiceChannelID string,
) {
	if h.linkHandler == nil {
		h.sendComponentUpdateResponse(w, "Authorization required. Use /link first, then accept the invite again.", nil)
		return
	}

	oauthURL := h.linkHandler.GenerateOAuthActionURL(discordUserID, &OAuthActionState{
		Type:           OAuthActionTypePartyAccept,
		PartyID:        partyID,
		JoinCode:       joinCode,
		GuildID:        guildID,
		VoiceChannelID: voiceChannelID,
	})

	h.sendComponentUpdateResponse(w, "Authorize your account to join this party.", []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:  ComponentTypeButton,
					Style: ButtonStyleLink,
					Label: "Authorize and Join",
					URL:   oauthURL,
				},
			},
		},
	})
}

// ResumeOAuthAction continues post-auth actions requested via OAuth state.
func (h *Handler) ResumeOAuthAction(
	ctx context.Context,
	action *OAuthActionState,
	discordUserID, agsUserID, accessToken string,
) (string, error) {
	if action == nil {
		return "", fmt.Errorf("missing oauth action")
	}

	switch action.Type {
	case OAuthActionTypePartyAccept:
		return h.resumePartyAcceptAction(ctx, action, discordUserID, agsUserID, accessToken)
	default:
		return "", fmt.Errorf("unsupported oauth action type: %s", action.Type)
	}
}

func (h *Handler) resumePartyAcceptAction(
	ctx context.Context,
	action *OAuthActionState,
	discordUserID, agsUserID, accessToken string,
) (string, error) {
	if h.sessionClient == nil {
		return "", fmt.Errorf("session client is not configured")
	}

	if _, err := h.sessionClient.JoinPartyByCodeAsUser(ctx, action.JoinCode, accessToken); err != nil {
		return "", fmt.Errorf("join party by code: %w", err)
	}

	voiceChannelID := normalizeVoiceChannelID(action.VoiceChannelID)
	if voiceChannelID == "" {
		voiceChannelID = h.resolvePartyVoiceChannelID(ctx, action.PartyID)
	}

	if action.GuildID != "" && voiceChannelID != "" && h.discordClient != nil {
		if err := h.discordClient.MoveUserToVoiceChannel(ctx, action.GuildID, discordUserID, voiceChannelID); err != nil {
			if isUserNotConnectedToVoiceError(err) {
				h.logger.Info("oauth action user is not connected to voice; sending manual-join reminder",
					"discord_id", discordUserID,
					"voice_channel_id", voiceChannelID,
				)
				if dmErr := h.sendDMToUser(
					ctx,
					discordUserID,
					fmt.Sprintf("You joined the party. Please join voice channel <#%s> manually.", voiceChannelID),
				); dmErr != nil {
					h.logger.Warn("failed to send manual voice-join reminder DM", "error", dmErr, "discord_id", discordUserID)
				}
				return "Party joined successfully. Please join the voice channel manually in Discord.", nil
			}
			h.logger.Warn("could not move oauth action user to voice channel", "error", err, "discord_id", discordUserID)
		}
	}

	h.logger.Info("user joined party via oauth action",
		"party_id", action.PartyID,
		"discord_id", discordUserID,
		"ags_id", agsUserID,
	)

	if voiceChannelID != "" {
		return fmt.Sprintf("Party joined successfully. Join voice: <#%s>.", voiceChannelID), nil
	}

	return "Party joined successfully. You can return to Discord.", nil
}

// sendComponentUpdateResponse sends a type 7 (UPDATE_MESSAGE) response to update the original message.
// If components is nil, buttons are removed entirely.
func (h *Handler) sendComponentUpdateResponse(w http.ResponseWriter, content string, components []Component) {
	if components == nil {
		components = []Component{}
	}
	response := InteractionResponse{
		Type: InteractionResponseTypeUpdateMessage,
		Data: &InteractionResponseData{
			Content:    content,
			Components: components,
		},
	}
	h.sendResponse(w, response)
}

// disabledVersusButtons returns the Accept/Decline buttons in a disabled state.
func disabledVersusButtons(customID string) []Component {
	// Derive the sibling custom_id prefix
	var acceptID, declineID string
	if strings.HasPrefix(customID, "versus_accept:") {
		acceptID = customID
		declineID = "versus_decline:" + strings.TrimPrefix(customID, "versus_accept:")
	} else {
		declineID = customID
		acceptID = "versus_accept:" + strings.TrimPrefix(customID, "versus_decline:")
	}

	return []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: acceptID,
					Disabled: true,
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: declineID,
					Disabled: true,
				},
			},
		},
	}
}

func disabledPartyButtons(customID string) []Component {
	var acceptID, declineID string
	if strings.HasPrefix(customID, "party_accept:") {
		acceptID = customID
		parts := strings.SplitN(customID, ":", 5)
		if len(parts) == 5 {
			declineID = fmt.Sprintf("party_decline:%s:_", parts[1])
		}
	} else {
		declineID = customID
		parts := strings.SplitN(customID, ":", 3)
		if len(parts) == 3 {
			acceptID = fmt.Sprintf("party_accept:%s:_:_:_", parts[1])
		}
	}

	return []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: acceptID,
					Disabled: true,
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: declineID,
					Disabled: true,
				},
			},
		},
	}
}

func disabledClanInviteButtons(customID string) []Component {
	var acceptID, declineID string
	if strings.HasPrefix(customID, "clan_invite_accept:") {
		inviteeID := strings.TrimPrefix(customID, "clan_invite_accept:")
		acceptID = customID
		declineID = "clan_invite_decline:" + inviteeID
	} else {
		inviteeID := strings.TrimPrefix(customID, "clan_invite_decline:")
		declineID = customID
		acceptID = "clan_invite_accept:" + inviteeID
	}

	return []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: acceptID,
					Disabled: true,
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: declineID,
					Disabled: true,
				},
			},
		},
	}
}

// sendDMToUser sends a plain text DM to a Discord user.
func (h *Handler) sendDMToUser(ctx context.Context, userID, content string) error {
	channelID, err := h.discordClient.CreateDMChannel(ctx, userID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}
	return h.discordClient.SendMessage(ctx, channelID, content, nil)
}

func extractDiscordUserID(interaction *Interaction) string {
	if interaction == nil {
		return ""
	}
	if interaction.Member != nil && interaction.Member.User != nil {
		return interaction.Member.User.ID
	}
	if interaction.User != nil {
		return interaction.User.ID
	}
	return ""
}

func isUserNotConnectedToVoiceError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "\"code\": 40032") || strings.Contains(msg, "target user is not connected to voice")
}

func intToString(value int) string {
	return fmt.Sprintf("%d", value)
}

// handleRankCommand handles the /rank slash command with subcommands.
func (h *Handler) handleRankCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	// Check if rank service is configured
	if h.leaderboardClient == nil || h.statisticsClient == nil || h.rankConfigGetter == nil || h.iamClient == nil {
		h.logger.Error("rank service not configured")
		h.sendEphemeralResponse(w, "Ranking feature is not configured.")
		return
	}

	// Get rank config
	rankConfig := h.rankConfigGetter()
	if rankConfig == nil {
		h.sendEphemeralResponse(w, "Ranking feature is not configured.")
		return
	}

	// Parse subcommand: "me" or "user"
	if len(interaction.Data.Options) == 0 {
		h.sendEphemeralResponse(w, "Invalid command. Use /rank me or /rank user @someone.")
		return
	}

	subcommand := interaction.Data.Options[0].Name
	callerDiscordID := extractDiscordUserID(interaction)

	var targetDiscordID string
	switch subcommand {
	case "me":
		targetDiscordID = callerDiscordID
	case "user":
		// Check if checking others is allowed
		if rankConfig.OnlyAllowMe {
			h.sendEphemeralResponse(w, "Checking other users' rankings is disabled.")
			return
		}
		// Extract target user from subcommand options
		if len(interaction.Data.Options[0].Options) == 0 {
			h.sendEphemeralResponse(w, "Please specify a user to check.")
			return
		}
		targetUserID, ok := interaction.Data.Options[0].Options[0].Value.(string)
		if !ok || targetUserID == "" {
			h.sendEphemeralResponse(w, "Invalid user specified.")
			return
		}
		targetDiscordID = targetUserID
	default:
		h.sendEphemeralResponse(w, "Invalid subcommand. Use /rank me or /rank user @someone.")
		return
	}

	// Look up AGS user by Discord ID
	namespace := os.Getenv("AB_NAMESPACE")
	agsUser, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", targetDiscordID)
	if err != nil || agsUser == nil || agsUser.UserID == nil || *agsUser.UserID == "" {
		h.logger.Error("failed to resolve AGS user by Discord ID", "error", err, "discord_id", targetDiscordID)
		if subcommand == "me" {
			h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		} else {
			h.sendEphemeralResponse(w, "That user's account is not linked.")
		}
		return
	}
	agsUserID := *agsUser.UserID

	// Fetch leaderboard rank and stats in parallel
	var wg sync.WaitGroup
	var rankResult *ags.UserRanking
	var statsResult map[string]float64
	var rankErr, statsErr error

	wg.Add(2)
	go func() {
		defer wg.Done()
		if rankConfig.LeaderboardID != "" {
			rankResult, rankErr = h.leaderboardClient.GetUserRanking(ctx, namespace, rankConfig.LeaderboardID, agsUserID)
		}
	}()
	go func() {
		defer wg.Done()
		if len(rankConfig.StatisticKeys) > 0 {
			statsResult, statsErr = h.statisticsClient.GetUserStatItems(ctx, namespace, agsUserID, rankConfig.StatisticKeys)
		} else {
			statsResult = make(map[string]float64)
		}
	}()
	wg.Wait()

	// Check for errors
	if rankErr != nil {
		h.logger.Error("failed to fetch leaderboard ranking", "error", rankErr, "user_id", agsUserID)
		h.sendEphemeralResponse(w, "Failed to fetch ranking data. Please try again later.")
		return
	}
	if statsErr != nil {
		h.logger.Error("failed to fetch statistics", "error", statsErr, "user_id", agsUserID)
		h.sendEphemeralResponse(w, "Failed to fetch ranking data. Please try again later.")
		return
	}

	// Prepare rank string
	rankStr := "Unranked"
	if rankResult != nil {
		rankStr = fmt.Sprintf("%d", rankResult.Rank)
	}

	// Prepare stats map as strings
	statsStrMap := make(map[string]string)
	for _, key := range rankConfig.StatisticKeys {
		if val, ok := statsResult[key]; ok {
			statsStrMap[key] = fmt.Sprintf("%.0f", val)
		} else {
			statsStrMap[key] = "N/A"
		}
	}

	// Render message from template
	discordMention := fmt.Sprintf("<@%s>", targetDiscordID)
	message := renderRankMessage(rankConfig.BotMessage, discordMention, rankStr, statsStrMap)

	h.logger.Info("rank command processed",
		"caller", callerDiscordID,
		"target", targetDiscordID,
		"ags_user", agsUserID,
		"rank", rankStr,
	)

	h.sendEphemeralResponse(w, message)
}

// renderRankMessage replaces template placeholders with actual values.
// Supported placeholders:
// - ${user} -> Discord mention
// - ${rank} -> Leaderboard rank or "Unranked"
// - ${<stat_key>} -> Stat value or "N/A"
func renderRankMessage(template, discordMention, rank string, stats map[string]string) string {
	if template == "" {
		template = "${user} is ranked #${rank}"
	}

	result := template
	result = strings.ReplaceAll(result, "${user}", discordMention)
	result = strings.ReplaceAll(result, "${rank}", rank)

	// Replace stat placeholders
	for key, value := range stats {
		placeholder := fmt.Sprintf("${%s}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result
}

// handleMatchCommand handles the /match slash command (admin-only).
// Creates a game session with multiple users, grouping them by party membership.
func (h *Handler) handleMatchCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	// Validate dependencies
	if h.sessionClient == nil || h.iamClient == nil || h.matchConfigGetter == nil {
		h.logger.Error("match dependencies not configured")
		h.sendEphemeralResponse(w, "Match command is not configured. Please contact an administrator.")
		return
	}

	// Get match config from CloudSave
	matchConfig := h.matchConfigGetter()
	if matchConfig == nil || matchConfig.PartyConfigurationName == "" {
		h.sendEphemeralResponse(w, "Match session configuration is not set up. Please contact an administrator.")
		return
	}

	// Extract all user IDs from command options (user1-user10)
	discordUserIDs := extractUserIDsFromOptions(interaction.Data.Options)
	if len(discordUserIDs) < 2 {
		h.sendEphemeralResponse(w, "Please specify at least 2 users.")
		return
	}

	// Check for duplicates
	if hasDuplicates(discordUserIDs) {
		h.sendEphemeralResponse(w, "Duplicate users detected. Each user can only be specified once.")
		return
	}

	// Resolve Discord IDs to AGS user IDs
	agsUsers, err := h.resolveDiscordToAGSUsers(ctx, discordUserIDs)
	if err != nil {
		h.logger.Error("failed to resolve users", "error", err)
		h.sendEphemeralResponse(w, err.Error())
		return
	}

	agsUserIDs := make([]string, 0, len(agsUsers))
	for _, u := range agsUsers {
		agsUserIDs = append(agsUserIDs, u.agsUserID)
	}

	// Query party memberships for all users
	partyInfoMap, err := h.sessionClient.GetUsersPartyInfo(ctx, agsUserIDs)
	if err != nil {
		h.logger.Error("failed to query party info", "error", err)
		h.sendEphemeralResponse(w, "Failed to check party memberships. Please try again.")
		return
	}

	// Build teams from party information
	teams, err := buildTeamsFromParties(agsUserIDs, partyInfoMap)
	if err != nil {
		h.sendEphemeralResponse(w, err.Error())
		return
	}

	// Create game session with teams
	sessionResp, err := h.sessionClient.CreateMatchSession(ctx, matchConfig.PartyConfigurationName, teams)
	if err != nil {
		h.logger.Error("failed to create match session", "error", err)
		h.sendEphemeralResponse(w, "Failed to create match session. Please try again.")
		return
	}

	// Build user mentions for response
	userMentions := make([]string, len(discordUserIDs))
	for i, uid := range discordUserIDs {
		userMentions[i] = fmt.Sprintf("<@%s>", uid)
	}

	message := fmt.Sprintf("Match created with %d teams! Players: %s\nOpen your game to join.",
		len(teams),
		strings.Join(userMentions, ", "))

	h.sendTextResponse(w, message)

	h.logger.Info("match session created",
		"session_id", *sessionResp.ID,
		"num_teams", len(teams),
		"num_players", len(discordUserIDs),
	)

	// Send DM with Launch Game button to each player asynchronously
	go func() {
		bgCtx := context.Background()
		for _, discordID := range discordUserIDs {
			dmContent := "A match has been created! Open your game to join."
			if err := h.sendDMWithLaunchButton(bgCtx, discordID, dmContent); err != nil {
				h.logger.Error("failed to send match DM to player",
					"error", err,
					"discord_id", discordID)
			}
		}
	}()
}

// resolvedUser holds a Discord user's Discord ID and corresponding AGS user ID.
type resolvedUser struct {
	discordUserID string
	agsUserID     string
}

// resolveDiscordToAGSUsers resolves multiple Discord user IDs to their AGS user IDs in parallel.
func (h *Handler) resolveDiscordToAGSUsers(ctx context.Context, discordUserIDs []string) ([]resolvedUser, error) {
	var results []resolvedUser
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for _, discordID := range discordUserIDs {
		wg.Add(1)
		go func(did string) {
			defer wg.Done()
			user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", did)
			mu.Lock()
			defer mu.Unlock()
			if err != nil || user == nil || user.UserID == nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("user <@%s> is not linked. They need to use /link first", did)
				}
				return
			}
			results = append(results, resolvedUser{
				discordUserID: did,
				agsUserID:     *user.UserID,
			})
		}(discordID)
	}

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return results, nil
}

// extractUserIDsFromOptions extracts user IDs from command options named user1, user2, etc.
func extractUserIDsFromOptions(options []InteractionDataOption) []string {
	var userIDs []string
	for _, opt := range options {
		if strings.HasPrefix(opt.Name, "user") && opt.Value != nil {
			if uid, ok := opt.Value.(string); ok && uid != "" {
				userIDs = append(userIDs, uid)
			}
		}
	}
	return userIDs
}

// hasDuplicates checks if there are duplicate strings in the slice.
func hasDuplicates(items []string) bool {
	seen := make(map[string]bool)
	for _, item := range items {
		if seen[item] {
			return true
		}
		seen[item] = true
	}
	return false
}

// buildTeamsFromParties organizes users into teams based on party membership.
// Each specified user's entire party becomes a team. Solo users become solo teams.
// Returns error if two specified users are in the same party (duplicate team).
func buildTeamsFromParties(userIDs []string, partyInfo map[string]*ags.UserPartyInfo) ([]*sessionclientmodels.ModelsTeam, error) {
	// First pass: check if any two specified users are in the same party
	partyToUser := make(map[string]string) // partyID -> first userID that had this party
	for _, uid := range userIDs {
		info := partyInfo[uid]
		if info != nil && info.PartyID != "" {
			if _, exists := partyToUser[info.PartyID]; exists {
				return nil, fmt.Errorf("users are in the same party and cannot be on separate teams. Please specify only one user per party")
			}
			partyToUser[info.PartyID] = uid
		}
	}

	// Second pass: build teams
	processedUsers := make(map[string]bool)
	var teams []*sessionclientmodels.ModelsTeam

	for _, uid := range userIDs {
		if processedUsers[uid] {
			continue
		}

		info := partyInfo[uid]

		if info == nil || info.PartyID == "" {
			// Solo user - create individual team
			team := &sessionclientmodels.ModelsTeam{
				UserIDs: []string{uid},
			}
			teams = append(teams, team)
			processedUsers[uid] = true
		} else {
			// User is in a party - include entire party as a team
			var teamMembers []string
			for _, memberID := range info.MemberIDs {
				teamMembers = append(teamMembers, memberID)
				processedUsers[memberID] = true
			}

			team := &sessionclientmodels.ModelsTeam{
				UserIDs: teamMembers,
			}
			teams = append(teams, team)
		}
	}

	return teams, nil
}

// launchGameComponents returns Launch Game button rows if game launch is enabled.
// Returns nil if game launch is not configured or disabled.
func (h *Handler) launchGameComponents() []Component {
	if h.gameLaunchConfigGetter == nil {
		return nil
	}
	cfg := h.gameLaunchConfigGetter()
	if cfg == nil || !cfg.Enabled || len(cfg.LaunchCommands) == 0 {
		return nil
	}
	if h.launchRedirectBaseURL == "" {
		h.logger.Warn("launch redirect base URL not set; skipping launch buttons")
		return nil
	}

	keys := make([]string, 0, len(cfg.LaunchCommands))
	for key := range cfg.LaunchCommands {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	buttons := make([]Component, 0, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(cfg.LaunchCommands[key]) == "" {
			continue
		}
		launchURL := fmt.Sprintf("%s/launch_game?key=%s", h.launchRedirectBaseURL, url.QueryEscape(key))
		buttons = append(buttons, Component{
			Type:  ComponentTypeButton,
			Style: ButtonStyleLink,
			Label: fmt.Sprintf("Launch from %s", titleCase(key)),
			URL:   launchURL,
		})
	}

	return chunkButtons(buttons)
}

func chunkButtons(buttons []Component) []Component {
	if len(buttons) == 0 {
		return nil
	}
	var rows []Component
	for i := 0; i < len(buttons); i += 5 {
		end := i + 5
		if end > len(buttons) {
			end = len(buttons)
		}
		rows = append(rows, Component{
			Type:       ComponentTypeActionRow,
			Components: buttons[i:end],
		})
	}
	return rows
}

func titleCase(input string) string {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return input
	}
	for i, part := range parts {
		lower := strings.ToLower(part)
		runes := []rune(lower)
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

// sendDMWithLaunchButton sends a DM to a user with the message and a Launch Game button.
func (h *Handler) sendDMWithLaunchButton(ctx context.Context, userID, content string) error {
	dmChannelID, err := h.discordClient.CreateDMChannel(ctx, userID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}

	components := h.launchGameComponents()
	return h.discordClient.SendMessage(ctx, dmChannelID, content, components)
}

// sendEphemeralResponse sends an ephemeral text message (only visible to the user).
func (h *Handler) sendEphemeralResponse(w http.ResponseWriter, content string) {
	response := InteractionResponse{
		Type: InteractionResponseTypeChannelMessageWithSource,
		Data: &InteractionResponseData{
			Content: content,
			Flags:   MessageFlagEphemeral,
		},
	}

	h.sendResponse(w, response)
}

func (h *Handler) sendDeferredEphemeralResponse(w http.ResponseWriter) {
	response := InteractionResponse{
		Type: InteractionResponseTypeDeferredChannelMessage,
		Data: &InteractionResponseData{
			Flags: MessageFlagEphemeral,
		},
	}
	h.sendResponse(w, response)
}

func (h *Handler) updateDeferredInteractionResponse(
	ctx context.Context,
	interaction *Interaction,
	content string,
	components []Component,
) {
	if interaction == nil {
		return
	}

	body := map[string]interface{}{
		"content": content,
	}
	if len(components) > 0 {
		body["components"] = components
	}

	payload, err := json.Marshal(body)
	if err != nil {
		h.logger.Error("failed to marshal deferred interaction payload", "error", err, "interaction_id", interaction.ID)
		return
	}

	endpoint := fmt.Sprintf(
		"%s/webhooks/%s/%s/messages/@original",
		discordAPIBase,
		url.PathEscape(strings.TrimSpace(interaction.ApplicationID)),
		url.PathEscape(strings.TrimSpace(interaction.Token)),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(payload))
	if err != nil {
		h.logger.Error("failed to create deferred interaction request", "error", err, "interaction_id", interaction.ID)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.logger.Error("failed to update deferred interaction response", "error", err, "interaction_id", interaction.ID)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		respBody, _ := io.ReadAll(resp.Body)
		h.logger.Error(
			"discord deferred interaction update failed",
			"status_code", resp.StatusCode,
			"body", string(respBody),
			"interaction_id", interaction.ID,
		)
	}
}

func (h *Handler) sendOAuthConsentResponse(w http.ResponseWriter, discordUserID, content string) {
	if h.linkHandler == nil {
		h.sendEphemeralResponse(w, "Authorization required. Use /link first, then retry.")
		return
	}

	oauthURL := h.linkHandler.GenerateOAuthURL(discordUserID)
	response := InteractionResponse{
		Type: InteractionResponseTypeChannelMessageWithSource,
		Data: &InteractionResponseData{
			Content: content,
			Flags:   MessageFlagEphemeral,
			Components: []Component{
				{
					Type: ComponentTypeActionRow,
					Components: []Component{
						{
							Type:  ComponentTypeButton,
							Style: ButtonStyleLink,
							Label: "Authorize",
							URL:   oauthURL,
						},
					},
				},
			},
		},
	}

	h.sendResponse(w, response)
}

// sendTextResponse sends a simple text message response.
func (h *Handler) sendTextResponse(w http.ResponseWriter, content string) {
	response := InteractionResponse{
		Type: InteractionResponseTypeChannelMessageWithSource,
		Data: &InteractionResponseData{
			Content: content,
		},
	}

	h.sendResponse(w, response)
}

// sendResponse marshals and sends the JSON response.
func (h *Handler) sendResponse(w http.ResponseWriter, response InteractionResponse) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// handleCreatePartyCommand handles party creation slash commands.
// Supports both legacy /create-party and new /party create payload shapes.
func (h *Handler) handleCreatePartyCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.sessionClient == nil || h.discordClient == nil || h.iamClient == nil || h.partyConfigGetter == nil || h.userTokenProvider == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}

	partyCfg := h.partyConfigGetter()
	if partyCfg == nil || !partyCfg.Enabled || partyCfg.SessionTemplateName == "" {
		h.sendEphemeralResponse(w, "Party feature is not enabled. Please contact an administrator.")
		return
	}

	leaderDiscordID := extractDiscordUserID(interaction)
	if leaderDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	// Extract all mentioned user IDs from options (type 6 = USER)
	var memberDiscordIDs []string
	seen := map[string]bool{leaderDiscordID: true}
	for _, opt := range createPartyMemberOptions(interaction) {
		uid, ok := opt.Value.(string)
		if !ok || uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true
		memberDiscordIDs = append(memberDiscordIDs, uid)
	}

	if len(memberDiscordIDs) == 0 {
		h.sendEphemeralResponse(w, "Please mention at least one user to invite to the party.")
		return
	}

	// Resolve all Discord IDs to AGS user IDs in parallel
	allDiscordIDs := append([]string{leaderDiscordID}, memberDiscordIDs...)
	agsUserMap, unlinked := h.resolveDiscordUsersToAGS(ctx, allDiscordIDs)

	if len(unlinked) > 0 {
		mentions := make([]string, len(unlinked))
		for i, uid := range unlinked {
			mentions[i] = fmt.Sprintf("<@%s>", uid)
		}
		h.sendEphemeralResponse(w, fmt.Sprintf(
			"The following users need to link their accounts first: %s. Use /link to get started.",
			strings.Join(mentions, ", "),
		))
		return
	}

	leaderAGSID := agsUserMap[leaderDiscordID]
	leaderAccessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, leaderAGSID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, leaderDiscordID, "Authorization required to create and join party. Please authorize and run /party create again.")
			return
		}
		h.logger.Error("failed to get leader user access token for party create",
			"error", err,
			"leader_discord_id", leaderDiscordID,
			"leader_ags_id", leaderAGSID,
		)
		h.sendEphemeralResponse(w, "Failed to authorize your account for party creation. Please try again.")
		return
	}

	// Respond immediately with a public message
	h.sendTextResponse(w, fmt.Sprintf("<@%s> is creating a party...", leaderDiscordID))

	// Do the rest asynchronously
	guildID := interaction.GuildID
	channelID := interaction.ChannelID
	leaderDisplayName := ""
	if interaction.Member != nil && interaction.Member.User != nil {
		leaderDisplayName = interaction.Member.User.GlobalName
		if leaderDisplayName == "" {
			leaderDisplayName = interaction.Member.User.Username
		}
	}

	go func() {
		bgCtx := context.Background()
		h.createPartyAsync(bgCtx, partyCfg, leaderDiscordID, leaderAGSID, leaderDisplayName,
			leaderAccessToken, memberDiscordIDs, agsUserMap, guildID, channelID)
	}()
}

func (h *Handler) handlePartyJoinCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.partyConfigGetter == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}
	partyCfg := h.partyConfigGetter()
	if partyCfg == nil || !partyCfg.Enabled {
		h.sendEphemeralResponse(w, "Party feature is not enabled. Please contact an administrator.")
		return
	}

	ops := h.getPartySessionOps()
	if ops == nil || (h.iamClient == nil && h.partyUserResolver == nil) {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}

	actorDiscordID := extractDiscordUserID(interaction)
	if actorDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	targetDiscordID, ok := partyTargetDiscordUserID(interaction, "join")
	if !ok {
		h.sendEphemeralResponse(w, "Please mention a user to join.")
		return
	}

	actorAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, actorDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		return
	}
	targetAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, targetDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Target user has not linked their account yet.")
		return
	}

	if err = ops.JoinUsersParty(ctx, actorAGSID, targetAGSID); err != nil {
		switch {
		case errors.Is(err, workflow.ErrActorAlreadyInParty):
			h.sendEphemeralResponse(w, "You are already in a party. Use /party leave first.")
		case errors.Is(err, workflow.ErrTargetNotInParty):
			h.sendEphemeralResponse(w, "That user is not currently in a party.")
		case errors.Is(err, usertoken.ErrUserAuthRequired):
			h.sendOAuthConsentResponse(w, actorDiscordID, "Authorization required to join party actions.")
		default:
			h.logger.Error("failed to join target user's party", "error", err, "actor_discord_id", actorDiscordID, "target_discord_id", targetDiscordID)
			h.sendEphemeralResponse(w, "Failed to join party. Please try again.")
		}
		return
	}

	h.sendEphemeralResponse(w, fmt.Sprintf("You joined <@%s>'s party.", targetDiscordID))
}

func (h *Handler) handlePartyLeaveCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.partyConfigGetter == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}
	partyCfg := h.partyConfigGetter()
	if partyCfg == nil || !partyCfg.Enabled {
		h.sendEphemeralResponse(w, "Party feature is not enabled. Please contact an administrator.")
		return
	}

	ops := h.getPartySessionOps()
	if ops == nil || (h.iamClient == nil && h.partyUserResolver == nil) {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}

	actorDiscordID := extractDiscordUserID(interaction)
	if actorDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	actorAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, actorDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		return
	}

	if err = ops.LeaveOwnParty(ctx, actorAGSID); err != nil {
		switch {
		case errors.Is(err, workflow.ErrActorNotInParty):
			h.sendEphemeralResponse(w, "You are not currently in a party.")
		case errors.Is(err, usertoken.ErrUserAuthRequired):
			h.sendOAuthConsentResponse(w, actorDiscordID, "Authorization required to leave party actions.")
		default:
			h.logger.Error("failed to leave party", "error", err, "actor_discord_id", actorDiscordID)
			h.sendEphemeralResponse(w, "Failed to leave party. Please try again.")
		}
		return
	}

	h.sendEphemeralResponse(w, "You left your party.")
}

func (h *Handler) handlePartyKickCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.partyConfigGetter == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}
	partyCfg := h.partyConfigGetter()
	if partyCfg == nil || !partyCfg.Enabled {
		h.sendEphemeralResponse(w, "Party feature is not enabled. Please contact an administrator.")
		return
	}

	ops := h.getPartySessionOps()
	if ops == nil || (h.iamClient == nil && h.partyUserResolver == nil) {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}

	actorDiscordID := extractDiscordUserID(interaction)
	if actorDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	targetDiscordID, ok := partyTargetDiscordUserID(interaction, "kick")
	if !ok {
		h.sendEphemeralResponse(w, "Please mention a user to kick.")
		return
	}

	actorAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, actorDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		return
	}
	targetAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, targetDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Target user has not linked their account yet.")
		return
	}

	warning, err := ops.KickFromOwnParty(ctx, actorAGSID, targetAGSID, interaction.GuildID, targetDiscordID)
	if err != nil {
		switch {
		case errors.Is(err, workflow.ErrSelfKickNotAllowed):
			h.sendEphemeralResponse(w, "You cannot kick yourself. Use /party leave.")
		case errors.Is(err, workflow.ErrActorNotInParty):
			h.sendEphemeralResponse(w, "You are not currently in a party.")
		case errors.Is(err, workflow.ErrTargetNotInParty):
			h.sendEphemeralResponse(w, "That user is not currently in a party.")
		case errors.Is(err, workflow.ErrPartyMismatch):
			h.sendEphemeralResponse(w, "That user is not in your party.")
		case errors.Is(err, workflow.ErrNotPartyLeader):
			h.sendEphemeralResponse(w, "Only the party leader can kick members.")
		case errors.Is(err, usertoken.ErrUserAuthRequired):
			h.sendOAuthConsentResponse(w, actorDiscordID, "Authorization required to kick party members.")
		default:
			h.logger.Error("failed to kick party member", "error", err, "actor_discord_id", actorDiscordID, "target_discord_id", targetDiscordID)
			h.sendEphemeralResponse(w, "Failed to kick party member. Please try again.")
		}
		return
	}

	msg := fmt.Sprintf("Removed <@%s> from the party.", targetDiscordID)
	if warning != "" {
		msg = msg + " " + warning
	}
	h.sendEphemeralResponse(w, msg)
}

func (h *Handler) handlePartyInviteCommand(ctx context.Context, w http.ResponseWriter, interaction *Interaction) {
	if h.partyConfigGetter == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}
	partyCfg := h.partyConfigGetter()
	if partyCfg == nil || !partyCfg.Enabled {
		h.sendEphemeralResponse(w, "Party feature is not enabled. Please contact an administrator.")
		return
	}
	if h.sessionClient == nil || h.iamClient == nil || h.userTokenProvider == nil || h.discordClient == nil {
		h.logger.Error("party dependencies not configured")
		h.sendEphemeralResponse(w, "Party feature is not configured. Please contact an administrator.")
		return
	}

	inviterDiscordID := extractDiscordUserID(interaction)
	if inviterDiscordID == "" {
		h.sendEphemeralResponse(w, "Could not determine your Discord user ID.")
		return
	}

	targetDiscordID, ok := partyTargetDiscordUserID(interaction, "invite")
	if !ok {
		h.sendEphemeralResponse(w, "Please mention a user to invite.")
		return
	}
	if targetDiscordID == inviterDiscordID {
		h.sendEphemeralResponse(w, "You cannot invite yourself.")
		return
	}

	inviterAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, inviterDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "Your account is not linked. Use /link first.")
		return
	}
	targetAGSID, err := h.resolveAGSUserIDByDiscordID(ctx, targetDiscordID)
	if err != nil {
		h.sendEphemeralResponse(w, "That user has not linked their account.")
		return
	}

	targetPartyInfo, err := h.sessionClient.GetUserPartyInfo(ctx, targetAGSID)
	if err != nil {
		h.logger.Error("failed to query target party info for invite",
			"error", err,
			"inviter_discord_id", inviterDiscordID,
			"target_discord_id", targetDiscordID,
			"target_ags_id", targetAGSID,
		)
		h.sendEphemeralResponse(w, "Failed to check target party status. Please try again.")
		return
	}
	if targetPartyInfo != nil && targetPartyInfo.PartyID != "" {
		h.sendEphemeralResponse(w, "That user is already in a party.")
		return
	}

	inviterAccessToken, err := h.userTokenProvider.GetAccessTokenForUser(ctx, inviterAGSID)
	if err != nil {
		if errors.Is(err, usertoken.ErrUserAuthRequired) {
			h.sendOAuthConsentResponse(w, inviterDiscordID, "Authorization required to invite party members. Please authorize and run /party invite again.")
			return
		}
		h.logger.Error("failed to get inviter access token for party invite",
			"error", err,
			"inviter_discord_id", inviterDiscordID,
			"inviter_ags_id", inviterAGSID,
		)
		h.sendEphemeralResponse(w, "Failed to authorize your account. Please try again.")
		return
	}

	currentParty, err := h.sessionClient.GetCurrentPartyAsUser(ctx, inviterAccessToken)
	if err != nil {
		h.logger.Error("failed to query inviter current party",
			"error", err,
			"inviter_discord_id", inviterDiscordID,
			"inviter_ags_id", inviterAGSID,
		)
		h.sendEphemeralResponse(w, "Failed to check your party. Please try again.")
		return
	}
	if currentParty == nil || currentParty.ID == nil || *currentParty.ID == "" {
		h.sendEphemeralResponse(w, "You are not currently in a party.")
		return
	}
	if currentParty.LeaderID == nil || *currentParty.LeaderID != inviterAGSID {
		h.sendEphemeralResponse(w, "Only the party leader can invite members.")
		return
	}

	partyID := *currentParty.ID
	joinCode := ""
	if currentParty.Code != nil {
		joinCode = *currentParty.Code
	}
	if joinCode == "" {
		joinCode, err = h.sessionClient.EnsurePartyJoinCodeAsUser(ctx, partyID, inviterAccessToken)
		if err != nil {
			h.logger.Error("failed to ensure party join code for invite",
				"error", err,
				"party_id", partyID,
				"inviter_discord_id", inviterDiscordID,
			)
			h.sendEphemeralResponse(w, "Failed to prepare party invite. Please try again.")
			return
		}
	}

	voiceChannelID := h.resolvePartyVoiceChannelID(ctx, partyID)
	h.sendEphemeralResponse(w, fmt.Sprintf("Processing invitation for <@%s>.", targetDiscordID))

	go func() {
		dmCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if dmErr := h.sendPartyInviteDM(
			dmCtx,
			inviterDiscordID,
			targetDiscordID,
			partyID,
			joinCode,
			interaction.GuildID,
			voiceChannelID,
		); dmErr != nil {
			h.logger.Error("failed to send party invite DM",
				"error", dmErr,
				"party_id", partyID,
				"inviter_discord_id", inviterDiscordID,
				"target_discord_id", targetDiscordID,
			)
		}
	}()
}

func (h *Handler) getPartySessionOps() PartySessionOps {
	if h.partySessionOps != nil {
		return h.partySessionOps
	}
	if h.sessionClient == nil || h.userTokenProvider == nil {
		return nil
	}
	return workflow.NewSessionOps(h.sessionClient, h.sessionClient, h.userTokenProvider, h.discordClient)
}

func normalizeVoiceChannelID(voiceChannelID string) string {
	voiceChannelID = strings.TrimSpace(voiceChannelID)
	if voiceChannelID == "" || voiceChannelID == "_" {
		return ""
	}
	return voiceChannelID
}

func (h *Handler) resolvePartyVoiceChannelID(ctx context.Context, partyID string) string {
	if voiceChannelID := h.getPartyVoiceChannel(partyID); voiceChannelID != "" {
		return voiceChannelID
	}
	if h.partyCache == nil || partyID == "" {
		return ""
	}

	voiceChannelID, err := h.partyCache.GetPartyVoiceChannelID(ctx, partyID)
	if err != nil {
		h.logger.Warn("failed to resolve party voice channel from cache", "error", err, "party_id", partyID)
		return ""
	}
	voiceChannelID = normalizeVoiceChannelID(voiceChannelID)
	if voiceChannelID != "" {
		h.setPartyVoiceChannel(partyID, voiceChannelID)
	}
	return voiceChannelID
}

func (h *Handler) cachePartyMetadata(ctx context.Context, partyID, guildID, voiceChannelID, leaderDiscordID string) {
	if h.partyCache == nil || partyID == "" {
		return
	}
	if err := h.partyCache.SetPartyMetadata(ctx, partyID, guildID, voiceChannelID, leaderDiscordID); err != nil {
		h.logger.Warn(
			"failed to cache party metadata",
			"error", err,
			"party_id", partyID,
			"guild_id", guildID,
			"voice_channel_id", voiceChannelID,
		)
	}
}

func (h *Handler) setPartyVoiceChannel(partyID, voiceChannelID string) {
	if partyID == "" || voiceChannelID == "" {
		return
	}
	h.partyVoiceMu.Lock()
	defer h.partyVoiceMu.Unlock()
	if h.partyVoiceChannels == nil {
		h.partyVoiceChannels = make(map[string]string)
	}
	h.partyVoiceChannels[partyID] = voiceChannelID
}

func (h *Handler) getPartyVoiceChannel(partyID string) string {
	if partyID == "" {
		return ""
	}
	h.partyVoiceMu.RLock()
	defer h.partyVoiceMu.RUnlock()
	if h.partyVoiceChannels == nil {
		return ""
	}
	return h.partyVoiceChannels[partyID]
}

func (h *Handler) resolveAGSUserIDByDiscordID(ctx context.Context, discordUserID string) (string, error) {
	if h.partyUserResolver != nil {
		return h.partyUserResolver(ctx, discordUserID)
	}
	if h.iamClient == nil {
		return "", fmt.Errorf("iam client is not configured")
	}
	user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordUserID)
	if err != nil {
		return "", fmt.Errorf("resolve AGS user by discord id: %w", err)
	}
	if user == nil || user.UserID == nil || *user.UserID == "" {
		return "", fmt.Errorf("discord user %s is not linked to an AGS account", discordUserID)
	}
	return *user.UserID, nil
}

// resolveDiscordUsersToAGS resolves Discord user IDs to AGS user IDs in parallel.
// Returns a map of discordID -> agsUserID and a slice of unlinked Discord IDs.
func (h *Handler) resolveDiscordUsersToAGS(ctx context.Context, discordIDs []string) (map[string]string, []string) {
	type result struct {
		discordID string
		agsUserID string
		linked    bool
	}

	results := make([]result, len(discordIDs))
	var wg sync.WaitGroup

	for i, did := range discordIDs {
		wg.Add(1)
		go func(idx int, discordID string) {
			defer wg.Done()
			user, err := h.iamClient.GetUserByPlatformUserID(ctx, "discord", discordID)
			if err != nil || user == nil || user.UserID == nil || *user.UserID == "" {
				results[idx] = result{discordID: discordID, linked: false}
				return
			}
			results[idx] = result{discordID: discordID, agsUserID: *user.UserID, linked: true}
		}(i, did)
	}
	wg.Wait()

	agsMap := make(map[string]string)
	var unlinked []string
	for _, r := range results {
		if r.linked {
			agsMap[r.discordID] = r.agsUserID
		} else {
			unlinked = append(unlinked, r.discordID)
		}
	}
	return agsMap, unlinked
}

func (h *Handler) createPartyAsync(
	ctx context.Context,
	partyCfg *config.PartyCloudSaveConfig,
	leaderDiscordID, leaderAGSID, leaderDisplayName string,
	leaderAccessToken string,
	memberDiscordIDs []string,
	agsUserMap map[string]string,
	guildID, channelID string,
) {
	// 1. Create AGS party
	partyResp, err := h.sessionClient.CreateParty(ctx, partyCfg.SessionTemplateName, leaderAGSID)
	if err != nil {
		h.logger.Error("failed to create AGS party", "error", err)
		_ = h.discordClient.SendMessage(ctx, channelID, "Failed to create party. Please try again later.", nil)
		return
	}

	partyID := ""
	joinCode := ""
	if partyResp.ID != nil {
		partyID = *partyResp.ID
	}
	if partyResp.Code != nil {
		joinCode = *partyResp.Code
	}

	h.logger.Info("AGS party created",
		"party_id", partyID,
		"join_code", joinCode,
		"leader", leaderDiscordID,
	)
	h.cachePartyMetadata(ctx, partyID, guildID, "", leaderDiscordID)

	// 1b. Ensure leader is an active joined member (not just invited).
	if joinCode == "" {
		h.logger.Error("missing join code for created party", "party_id", partyID, "leader", leaderDiscordID)
		_ = h.discordClient.SendMessage(ctx, channelID, "Failed to finalize party setup: missing join code.", nil)
		return
	}
	if _, err = h.sessionClient.JoinPartyByCodeAsUser(ctx, joinCode, leaderAccessToken); err != nil {
		h.logger.Error("failed to auto-join leader to created party",
			"error", err,
			"party_id", partyID,
			"leader", leaderDiscordID,
			"leader_ags_id", leaderAGSID,
		)
		_ = h.discordClient.SendMessage(ctx, channelID,
			fmt.Sprintf("Party was created but <@%s> could not be joined automatically. Please run /link and retry /party create.", leaderDiscordID),
			nil,
		)
		return
	}

	// 2. Create Discord voice channel
	categoryRef := partyCfg.VoiceChannelCategory
	if categoryRef == "" {
		categoryRef = "Parties"
	}
	voiceChannelName := "Party"
	if leaderDisplayName != "" {
		voiceChannelName = fmt.Sprintf("Party - %s", leaderDisplayName)
	}

	voiceChannelID := ""
	categoryID, err := h.findOrCreateCategory(ctx, guildID, categoryRef)
	if err != nil {
		h.logger.Error("failed to find/create category", "error", err, "category", categoryRef)
	} else {
		voiceChannel, createErr := h.discordClient.CreateGuildChannel(ctx, guildID, voiceChannelName, 2, categoryID)
		if createErr != nil {
			h.logger.Error("failed to create voice channel", "error", createErr)
		} else {
			voiceChannelID = voiceChannel.ID
			h.logger.Info("voice channel created", "channel_id", voiceChannelID, "name", voiceChannelName)
			h.setPartyVoiceChannel(partyID, voiceChannelID)
			h.cachePartyMetadata(ctx, partyID, guildID, voiceChannelID, leaderDiscordID)

			if moveErr := h.discordClient.MoveUserToVoiceChannel(ctx, guildID, leaderDiscordID, voiceChannelID); moveErr != nil {
				h.logger.Warn("could not move leader to voice channel (may not be in voice)", "error", moveErr)
			}
		}
	}

	// 3. Post confirmation to guild channel
	voiceChannelMention := ""
	if voiceChannelID != "" {
		voiceChannelMention = fmt.Sprintf(" Join voice: <#%s>", voiceChannelID)
	}
	memberMentions := make([]string, len(memberDiscordIDs))
	for i, mid := range memberDiscordIDs {
		memberMentions[i] = fmt.Sprintf("<@%s>", mid)
	}
	confirmMsg := fmt.Sprintf("Party created by <@%s>! Invited: %s.%s",
		leaderDiscordID, strings.Join(memberMentions, ", "), voiceChannelMention)
	_ = h.discordClient.SendMessage(ctx, channelID, confirmMsg, nil)

	// 4. Send DM invitations to each member
	for _, memberDiscordID := range memberDiscordIDs {
		if err := h.sendPartyInviteDM(ctx, leaderDiscordID, memberDiscordID, partyID, joinCode, guildID, voiceChannelID); err != nil {
			h.logger.Error("failed to send party invite DM",
				"error", err,
				"invitee", memberDiscordID,
			)
		}
	}
}

func createPartyMemberOptions(interaction *Interaction) []InteractionDataOption {
	if interaction == nil || interaction.Data == nil {
		return nil
	}

	options := interaction.Data.Options
	if len(options) == 0 {
		return nil
	}

	// New command format: /party create member1:...
	if options[0].Type == discordOptionTypeSubcommand && options[0].Name == "create" {
		return options[0].Options
	}

	// Legacy command format: /create-party member1:...
	return options
}

func partySubcommandOptions(interaction *Interaction, subcommandName string) []InteractionDataOption {
	if interaction == nil || interaction.Data == nil {
		return nil
	}
	options := interaction.Data.Options
	if len(options) == 0 {
		return nil
	}
	first := options[0]
	if first.Type == discordOptionTypeSubcommand && first.Name == subcommandName {
		return first.Options
	}
	return nil
}

func clanSubcommandOptions(interaction *Interaction, subcommandName string) []InteractionDataOption {
	if interaction == nil || interaction.Data == nil {
		return nil
	}
	options := interaction.Data.Options
	if len(options) == 0 {
		return nil
	}
	first := options[0]
	if first.Type == discordOptionTypeSubcommand && first.Name == subcommandName {
		return first.Options
	}
	return nil
}

func optionString(options []InteractionDataOption, optionName string) string {
	for _, opt := range options {
		if optionName != "" && opt.Name != optionName {
			continue
		}
		if value, ok := opt.Value.(string); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func hasClanAdminPermission(interaction *Interaction) bool {
	if interaction == nil || interaction.Member == nil {
		return false
	}

	raw := strings.TrimSpace(interaction.Member.Permissions)
	if raw == "" {
		return false
	}

	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return false
	}

	const (
		permissionAdministrator = 1 << 3
		permissionManageGuild   = 1 << 5
		permissionManageRoles   = 1 << 28
	)

	return value&permissionAdministrator != 0 ||
		value&permissionManageGuild != 0 ||
		value&permissionManageRoles != 0
}

func partyTargetDiscordUserID(interaction *Interaction, subcommandName string) (string, bool) {
	options := partySubcommandOptions(interaction, subcommandName)
	if len(options) == 0 {
		return "", false
	}
	for _, opt := range options {
		if uid, ok := opt.Value.(string); ok && uid != "" {
			return uid, true
		}
	}
	return "", false
}

func clanTargetDiscordUserID(interaction *Interaction, subcommandName string) (string, bool) {
	options := clanSubcommandOptions(interaction, subcommandName)
	if len(options) == 0 {
		return "", false
	}
	for _, opt := range options {
		if uid, ok := opt.Value.(string); ok && uid != "" {
			return uid, true
		}
	}
	return "", false
}

func (h *Handler) findOrCreateCategory(ctx context.Context, guildID, categoryRef string) (string, error) {
	channels, err := h.discordClient.GetGuildChannels(ctx, guildID)
	if err != nil {
		return "", fmt.Errorf("get guild channels: %w", err)
	}

	resolvedID, createName, err := resolveCategory(channels, categoryRef)
	if err != nil {
		return "", err
	}
	if resolvedID != "" {
		return resolvedID, nil
	}

	category, err := h.discordClient.CreateGuildChannel(ctx, guildID, createName, 4, "")
	if err != nil {
		return "", fmt.Errorf("create category: %w", err)
	}
	return category.ID, nil
}

func resolveCategory(channels []Channel, categoryRef string) (resolvedID, createName string, err error) {
	ref := strings.TrimSpace(categoryRef)
	if ref == "" {
		ref = "Parties"
	}

	if isLikelyDiscordID(ref) {
		for _, ch := range channels {
			if ch.Type == 4 && ch.ID == ref {
				return ch.ID, "", nil
			}
		}
		return "", "", fmt.Errorf("voice category id %s not found", ref)
	}

	for _, ch := range channels {
		if ch.Type == 4 && strings.EqualFold(ch.Name, ref) {
			return ch.ID, "", nil
		}
	}

	return "", ref, nil
}

func isLikelyDiscordID(value string) bool {
	if len(value) < 17 || len(value) > 20 {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (h *Handler) sendPartyInviteDM(ctx context.Context, leaderDiscordID, inviteeDiscordID, partyID, joinCode, guildID, voiceChannelID string) error {
	dmChannelID, err := h.discordClient.CreateDMChannel(ctx, inviteeDiscordID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}

	content := fmt.Sprintf("<@%s> invited you to join their party!", leaderDiscordID)
	components := []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: fmt.Sprintf("party_accept:%s:%s:%s:%s", partyID, joinCode, guildID, voiceChannelID),
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: fmt.Sprintf("party_decline:%s:%s", partyID, inviteeDiscordID),
				},
			},
		},
	}

	return h.discordClient.SendMessage(ctx, dmChannelID, content, components)
}

func (h *Handler) sendClanInviteDM(ctx context.Context, inviterDiscordID, inviteeDiscordID string) error {
	dmChannelID, err := h.discordClient.CreateDMChannel(ctx, inviteeDiscordID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}

	content := fmt.Sprintf("<@%s> invited you to join their clan!", inviterDiscordID)
	components := []Component{
		{
			Type: ComponentTypeActionRow,
			Components: []Component{
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleSuccess,
					Label:    "Accept",
					CustomID: fmt.Sprintf("clan_invite_accept:%s", inviteeDiscordID),
				},
				{
					Type:     ComponentTypeButton,
					Style:    ButtonStyleDanger,
					Label:    "Decline",
					CustomID: fmt.Sprintf("clan_invite_decline:%s", inviteeDiscordID),
				},
			},
		},
	}

	return h.discordClient.SendMessage(ctx, dmChannelID, content, components)
}
