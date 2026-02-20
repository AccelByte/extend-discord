// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"extend-discord/pkg/ags"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
)

const (
	discordAPIBase             = "https://discord.com/api/v10"
	discordOAuthBase           = "https://discord.com/oauth2/authorize"
	platformIDDiscord          = "discord"
	stateValidityPeriod        = 10 * time.Minute
	OAuthActionTypePartyAccept = "party_accept"
)

// LinkConfig holds configuration for Discord account linking.
type LinkConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	StateSecret  string // Secret for HMAC signing state parameter
	BasePath     string // URL base path (e.g., /discord)
}

// OAuthActionState contains serialized action data that can be resumed after OAuth.
type OAuthActionState struct {
	Type           string `json:"type"`
	PartyID        string `json:"partyId,omitempty"`
	JoinCode       string `json:"joinCode,omitempty"`
	GuildID        string `json:"guildId,omitempty"`
	VoiceChannelID string `json:"voiceChannelId,omitempty"`
}

// OAuthState contains the verified callback state payload.
type OAuthState struct {
	DiscordUserID string
	Timestamp     int64
	Action        *OAuthActionState
}

// OAuthActionResumer executes deferred actions once OAuth succeeds.
type OAuthActionResumer interface {
	ResumeOAuthAction(ctx context.Context, action *OAuthActionState, discordUserID, agsUserID, accessToken string) (string, error)
}

// RefreshTokenStore persists AGS refresh tokens for users.
type RefreshTokenStore interface {
	SaveRefreshToken(ctx context.Context, userID, refreshToken string, refreshExpiresIn int32) error
}

type oauthStatePayload struct {
	DiscordUserID string            `json:"discordUserId"`
	Timestamp     int64             `json:"ts"`
	Action        *OAuthActionState `json:"action,omitempty"`
}

// LinkHandler handles Discord account linking OAuth flow.
type LinkHandler struct {
	config            *LinkConfig
	iamClient         *ags.IAMClient
	logger            *slog.Logger
	actionResumer     OAuthActionResumer
	refreshTokenStore RefreshTokenStore
}

// NewLinkHandler creates a new link handler.
func NewLinkHandler(config *LinkConfig, iamClient *ags.IAMClient, logger *slog.Logger) *LinkHandler {
	return &LinkHandler{
		config:    config,
		iamClient: iamClient,
		logger:    logger,
	}
}

// SetOAuthActionResumer sets action continuation callback used by OAuth callback flow.
func (h *LinkHandler) SetOAuthActionResumer(resumer OAuthActionResumer) {
	h.actionResumer = resumer
}

// SetRefreshTokenStore sets refresh token persistence used by OAuth callback flow.
func (h *LinkHandler) SetRefreshTokenStore(store RefreshTokenStore) {
	h.refreshTokenStore = store
}

// GenerateOAuthURL generates the Discord OAuth2 authorization URL.
func (h *LinkHandler) GenerateOAuthURL(discordUserID string) string {
	return h.buildOAuthURL(h.generateState(discordUserID, nil))
}

// GenerateOAuthActionURL generates the Discord OAuth URL for action resume flow.
func (h *LinkHandler) GenerateOAuthActionURL(discordUserID string, action *OAuthActionState) string {
	return h.buildOAuthURL(h.generateState(discordUserID, action))
}

func (h *LinkHandler) buildOAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", h.config.ClientID)
	params.Set("redirect_uri", h.config.RedirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "identify")
	params.Set("state", state)

	return fmt.Sprintf("%s?%s", discordOAuthBase, params.Encode())
}

// generateState creates an HMAC-signed state parameter in compact payload form.
func (h *LinkHandler) generateState(discordUserID string, action *OAuthActionState) string {
	payload := h.buildStatePayload(discordUserID, time.Now().Unix(), action)
	signature := h.signState(payload)
	return base64.RawURLEncoding.EncodeToString([]byte(payload + ":" + signature))
}

func (h *LinkHandler) signState(data string) string {
	mac := hmac.New(sha256.New, []byte(h.config.StateSecret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func (h *LinkHandler) buildStatePayload(discordUserID string, ts int64, action *OAuthActionState) string {
	if action == nil || action.Type == "" {
		return fmt.Sprintf("v2:%s:%d", discordUserID, ts)
	}

	switch action.Type {
	case OAuthActionTypePartyAccept:
		// Keep payload compact to stay below Discord button URL length limits.
		if action.PartyID != "" {
			return fmt.Sprintf("v2:%s:%d:%s:%s:%s", discordUserID, ts, action.Type, action.JoinCode, action.PartyID)
		}
		return fmt.Sprintf("v2:%s:%d:%s:%s", discordUserID, ts, action.Type, action.JoinCode)
	default:
		return fmt.Sprintf("v2:%s:%d", discordUserID, ts)
	}
}

// verifyState verifies the state parameter and supports compact v2, legacy v2 JSON, and legacy v1 formats.
func (h *LinkHandler) verifyState(state string) (*OAuthState, error) {
	verified, err := h.verifyStateCompactV2(state)
	if err == nil {
		return verified, nil
	}

	// Compatibility with the previous v2 JSON format.
	verifiedJSON, jsonErr := h.verifyStateJSONV2(state)
	if jsonErr == nil {
		return verifiedJSON, nil
	}

	// Legacy state support: "<discordID>:<timestamp>:<signature>".
	legacyUserID, legacyErr := h.verifyLegacyState(state)
	if legacyErr != nil {
		return nil, err
	}

	return &OAuthState{
		DiscordUserID: legacyUserID,
		Timestamp:     time.Now().Unix(),
	}, nil
}

func (h *LinkHandler) verifyStateCompactV2(state string) (*OAuthState, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(state)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid state encoding: %w", err)
	}

	raw := string(decoded)
	sigIdx := strings.LastIndex(raw, ":")
	if sigIdx <= 0 || sigIdx >= len(raw)-1 {
		return nil, fmt.Errorf("invalid state format")
	}

	payload := raw[:sigIdx]
	providedSig := raw[sigIdx+1:]
	expectedSig := h.signState(payload)
	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return nil, fmt.Errorf("invalid state signature")
	}

	parts := strings.Split(payload, ":")
	if len(parts) < 3 || parts[0] != "v2" {
		return nil, fmt.Errorf("invalid compact state format")
	}

	discordUserID := parts[1]
	if discordUserID == "" {
		return nil, fmt.Errorf("missing discord user id")
	}

	var ts int64
	if _, err = fmt.Sscanf(parts[2], "%d", &ts); err != nil || ts <= 0 {
		return nil, fmt.Errorf("invalid timestamp")
	}

	stateTS := time.Unix(ts, 0)
	if time.Since(stateTS) > stateValidityPeriod {
		return nil, fmt.Errorf("state expired")
	}
	if stateTS.After(time.Now().Add(1 * time.Minute)) {
		return nil, fmt.Errorf("invalid state timestamp")
	}

	var action *OAuthActionState
	if len(parts) >= 5 {
		switch parts[3] {
		case OAuthActionTypePartyAccept:
			action = &OAuthActionState{
				Type:     OAuthActionTypePartyAccept,
				JoinCode: parts[4],
			}
			if len(parts) >= 6 {
				action.PartyID = parts[5]
			}
		default:
			return nil, fmt.Errorf("unsupported action type")
		}
	}
	if err = validateOAuthAction(action); err != nil {
		return nil, err
	}

	return &OAuthState{
		DiscordUserID: discordUserID,
		Timestamp:     ts,
		Action:        action,
	}, nil
}

func (h *LinkHandler) verifyStateJSONV2(state string) (*OAuthState, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(state)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid state encoding: %w", err)
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid state format")
	}

	payloadEncoded := parts[0]
	providedSig := parts[1]
	expectedSig := h.signState(payloadEncoded)
	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return nil, fmt.Errorf("invalid state signature")
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(payloadEncoded)
	if err != nil {
		payloadJSON, err = base64.URLEncoding.DecodeString(payloadEncoded)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid state payload encoding: %w", err)
	}

	var payload oauthStatePayload
	if err = json.Unmarshal(payloadJSON, &payload); err != nil {
		return nil, fmt.Errorf("invalid state payload: %w", err)
	}
	if payload.DiscordUserID == "" || payload.Timestamp <= 0 {
		return nil, fmt.Errorf("invalid state payload")
	}

	stateTS := time.Unix(payload.Timestamp, 0)
	if time.Since(stateTS) > stateValidityPeriod {
		return nil, fmt.Errorf("state expired")
	}
	if stateTS.After(time.Now().Add(1 * time.Minute)) {
		return nil, fmt.Errorf("invalid state timestamp")
	}
	if err = validateOAuthAction(payload.Action); err != nil {
		return nil, err
	}

	return &OAuthState{
		DiscordUserID: payload.DiscordUserID,
		Timestamp:     payload.Timestamp,
		Action:        payload.Action,
	}, nil
}

func (h *LinkHandler) verifyLegacyState(state string) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(state)
	}
	if err != nil {
		return "", fmt.Errorf("invalid state encoding: %w", err)
	}

	parts := strings.Split(string(decoded), ":")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid state format")
	}

	discordUserID := parts[0]
	timestamp := parts[1]
	providedSig := parts[2]

	expectedSig := h.signState(fmt.Sprintf("%s:%s", discordUserID, timestamp))
	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return "", fmt.Errorf("invalid state signature")
	}

	var ts int64
	if _, err := fmt.Sscanf(timestamp, "%d", &ts); err != nil {
		return "", fmt.Errorf("invalid timestamp: %w", err)
	}

	if time.Since(time.Unix(ts, 0)) > stateValidityPeriod {
		return "", fmt.Errorf("state expired")
	}

	return discordUserID, nil
}

func validateOAuthAction(action *OAuthActionState) error {
	if action == nil {
		return nil
	}
	if action.Type == "" {
		return fmt.Errorf("missing action type")
	}

	switch action.Type {
	case OAuthActionTypePartyAccept:
		if action.JoinCode == "" {
			return fmt.Errorf("missing action join code")
		}
		return nil
	default:
		return fmt.Errorf("unsupported action type")
	}
}

// HandleCallback handles the OAuth callback from Discord.
func (h *LinkHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	// Recover from panics to prevent empty responses
	defer func() {
		if rec := recover(); rec != nil {
			h.logger.Error("panic in callback handler", "panic", rec)
			h.redirectToError(w, r, "An unexpected error occurred")
		}
	}()

	ctx := r.Context()

	h.logger.Info("received OAuth callback", "url", r.URL.String())

	// Extract query parameters
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	errorParam := r.URL.Query().Get("error")

	// Handle OAuth errors
	if errorParam != "" {
		errorDesc := r.URL.Query().Get("error_description")
		h.logger.Warn("Discord OAuth error", "error", errorParam, "description", errorDesc)
		h.redirectToError(w, r, "Discord authorization was denied or failed")
		return
	}

	if code == "" || state == "" {
		h.logger.Warn("missing code or state in callback")
		h.redirectToError(w, r, "Invalid callback parameters")
		return
	}

	// Verify state parameter
	oauthState, err := h.verifyState(state)
	if err != nil {
		h.logger.Warn("state verification failed", "error", err)
		h.redirectToError(w, r, "Invalid or expired session")
		return
	}

	h.logger.Info("processing OAuth callback",
		"discord_user_id", oauthState.DiscordUserID,
		"code_length", len(code),
		"action_type", actionType(oauthState.Action),
	)

	// Call AGS PlatformTokenGrant with the Discord auth code
	h.logger.Info("calling PlatformTokenGrant", "platform", platformIDDiscord)
	result, err := h.iamClient.PlatformTokenGrant(ctx, platformIDDiscord, code, false)
	if err != nil {
		h.logger.Error("PlatformTokenGrant failed", "error", err, "error_type", fmt.Sprintf("%T", err))
		h.redirectToError(w, r, "Failed to verify Discord account. Please ensure Discord platform is configured in AGS.")
		return
	}
	h.logger.Info("PlatformTokenGrant completed", "success", result.Success, "has_linking_token", result.LinkingToken != "")

	if oauthState.Action != nil {
		h.handleActionCallback(ctx, w, r, oauthState, result)
		return
	}

	if result.Success {
		// Discord is already linked to an AGS account
		h.logger.Info("Discord already linked", "discord_user_id", oauthState.DiscordUserID)
		displayName := ""
		userID := ""
		if result.Token != nil {
			displayName = result.Token.DisplayName
			userID = result.Token.UserID
			if h.refreshTokenStore != nil {
				if err = h.persistRefreshToken(ctx, result.Token); err != nil {
					h.logger.Warn("failed to persist refresh token", "error", err, "user_id", userID)
				}
			}
		}

		// Check if the user's email is verified
		if userID != "" {
			user, userErr := h.iamClient.GetUserByID(ctx, userID)
			if userErr != nil {
				h.logger.Warn("failed to get user info for verification check", "error", userErr, "user_id", userID)
			} else if user.EmailVerified == nil || !*user.EmailVerified {
				h.logger.Info("user email not verified, redirecting to verify page", "user_id", userID)
				email := ""
				if user.EmailAddress != nil {
					email = *user.EmailAddress
				}
				// Send verification code
				if email != "" {
					if sendErr := h.iamClient.SendVerificationCode(ctx, userID, email); sendErr != nil {
						h.logger.Warn("failed to send verification code", "error", sendErr, "user_id", userID)
					}
				}
				h.redirectToVerifyEmail(w, r, userID, email, oauthState.DiscordUserID, displayName)
				return
			}
		}

		h.redirectToAlreadyLinked(w, r, oauthState.DiscordUserID, displayName, userID)
		return
	}

	// Discord is not linked - redirect to connect page with linking token
	h.logger.Info("Discord not linked, redirecting to connect page",
		"discord_user_id", oauthState.DiscordUserID,
		"has_linking_token", result.LinkingToken != "")

	h.redirectToConnect(w, r, result.LinkingToken, oauthState.DiscordUserID)
}

func actionType(action *OAuthActionState) string {
	if action == nil {
		return ""
	}
	return action.Type
}

func (h *LinkHandler) handleActionCallback(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
	oauthState *OAuthState,
	result *ags.PlatformTokenResult,
) {
	if !result.Success {
		h.redirectToError(w, r, "Your Discord account is not linked. Please use /link in Discord first.")
		return
	}
	if result.Token == nil || result.Token.UserID == "" || result.Token.AccessToken == nil || *result.Token.AccessToken == "" {
		h.redirectToError(w, r, "Failed to authorize your account. Please try again.")
		return
	}
	if h.actionResumer == nil {
		h.redirectToError(w, r, "Action resume is not configured.")
		return
	}

	if err := h.persistRefreshToken(ctx, result.Token); err != nil {
		h.logger.Error("failed to persist refresh token for action callback", "error", err, "user_id", result.Token.UserID)
		h.redirectToError(w, r, "Failed to store authorization token. Please try again.")
		return
	}

	message, err := h.actionResumer.ResumeOAuthAction(
		ctx,
		oauthState.Action,
		oauthState.DiscordUserID,
		result.Token.UserID,
		*result.Token.AccessToken,
	)
	if err != nil {
		h.logger.Error("failed to resume oauth action", "error", err, "action_type", oauthState.Action.Type)
		h.redirectToError(w, r, "Failed to continue requested action. Please return to Discord and try again.")
		return
	}
	if message == "" {
		message = "Action completed successfully."
	}

	h.redirectToSuccessWithMessage(w, r, oauthState.DiscordUserID, result.Token.DisplayName, message)
}

func (h *LinkHandler) persistRefreshToken(ctx context.Context, token *iamclientmodels.OauthmodelTokenResponseV3) error {
	if h.refreshTokenStore == nil {
		return fmt.Errorf("refresh token store is not configured")
	}
	if token == nil || token.UserID == "" || token.RefreshToken == "" {
		return fmt.Errorf("missing refresh token data from oauth response")
	}
	return h.refreshTokenStore.SaveRefreshToken(ctx, token.UserID, token.RefreshToken, token.RefreshExpiresIn)
}

// redirectToConnect redirects to the frontend connect page.
func (h *LinkHandler) redirectToConnect(w http.ResponseWriter, r *http.Request, linkingToken, discordUserID string) {
	connectURL := fmt.Sprintf("%s/link/connect?token=%s&discord_id=%s",
		h.config.BasePath,
		url.QueryEscape(linkingToken),
		url.QueryEscape(discordUserID),
	)
	http.Redirect(w, r, connectURL, http.StatusFound)
}

// redirectToAlreadyLinked redirects to the already-linked page.
func (h *LinkHandler) redirectToAlreadyLinked(w http.ResponseWriter, r *http.Request, discordUserID, displayName, userID string) {
	alreadyLinkedURL := fmt.Sprintf("%s/link/already-linked?discord_id=%s&display_name=%s&user_id=%s",
		h.config.BasePath,
		url.QueryEscape(discordUserID),
		url.QueryEscape(displayName),
		url.QueryEscape(userID),
	)
	http.Redirect(w, r, alreadyLinkedURL, http.StatusFound)
}

// redirectToError redirects to the error page.
func (h *LinkHandler) redirectToError(w http.ResponseWriter, r *http.Request, message string) {
	errorURL := fmt.Sprintf("%s/link/error?message=%s",
		h.config.BasePath,
		url.QueryEscape(message),
	)
	http.Redirect(w, r, errorURL, http.StatusFound)
}

// redirectToVerifyEmail redirects to the email verification page.
func (h *LinkHandler) redirectToVerifyEmail(w http.ResponseWriter, r *http.Request, userID, email, discordUserID, displayName string) {
	verificationToken := GenerateSignedToken(h.config.StateSecret, userID)
	verifyURL := fmt.Sprintf("%s/link/verify-email?user_id=%s&email=%s&discord_id=%s&display_name=%s&verification_token=%s",
		h.config.BasePath,
		url.QueryEscape(userID),
		url.QueryEscape(email),
		url.QueryEscape(discordUserID),
		url.QueryEscape(displayName),
		url.QueryEscape(verificationToken),
	)
	http.Redirect(w, r, verifyURL, http.StatusFound)
}

// redirectToSuccess redirects to the success page.
func (h *LinkHandler) redirectToSuccess(w http.ResponseWriter, r *http.Request, discordUserID, displayName string) {
	h.redirectToSuccessWithMessage(w, r, discordUserID, displayName, "")
}

func (h *LinkHandler) redirectToSuccessWithMessage(w http.ResponseWriter, r *http.Request, discordUserID, displayName, message string) {
	successURL := fmt.Sprintf("%s/link/success?discord_id=%s&display_name=%s&message=%s",
		h.config.BasePath,
		url.QueryEscape(discordUserID),
		url.QueryEscape(displayName),
		url.QueryEscape(message),
	)
	http.Redirect(w, r, successURL, http.StatusFound)
}

// DiscordUser represents a Discord user from the API.
type DiscordUser struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Discriminator string `json:"discriminator"`
	GlobalName    string `json:"global_name"`
	Avatar        string `json:"avatar"`
}

// exchangeCodeForToken exchanges the OAuth code for an access token.
// Note: This is used to get Discord user info, not for AGS linking.
func (h *LinkHandler) exchangeCodeForToken(code string) (string, error) {
	data := url.Values{}
	data.Set("client_id", h.config.ClientID)
	data.Set("client_secret", h.config.ClientSecret)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", h.config.RedirectURI)

	req, err := http.NewRequest(http.MethodPost, discordAPIBase+"/oauth2/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token exchange failed with status: %d", resp.StatusCode)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

// getDiscordUser fetches the current user from Discord API.
func (h *LinkHandler) getDiscordUser(accessToken string) (*DiscordUser, error) {
	req, err := http.NewRequest(http.MethodGet, discordAPIBase+"/users/@me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user with status: %d", resp.StatusCode)
	}

	var user DiscordUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}
