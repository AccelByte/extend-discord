// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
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
)

const (
	discordAPIBase      = "https://discord.com/api/v10"
	discordOAuthBase    = "https://discord.com/oauth2/authorize"
	platformIDDiscord   = "discord"
	stateValidityPeriod = 10 * time.Minute
)

// LinkConfig holds configuration for Discord account linking.
type LinkConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	StateSecret  string // Secret for HMAC signing state parameter
	BasePath     string // URL base path (e.g., /discord)
}

// LinkHandler handles Discord account linking OAuth flow.
type LinkHandler struct {
	config    *LinkConfig
	iamClient *ags.IAMClient
	logger    *slog.Logger
}

// NewLinkHandler creates a new link handler.
func NewLinkHandler(config *LinkConfig, iamClient *ags.IAMClient, logger *slog.Logger) *LinkHandler {
	return &LinkHandler{
		config:    config,
		iamClient: iamClient,
		logger:    logger,
	}
}

// GenerateOAuthURL generates the Discord OAuth2 authorization URL.
func (h *LinkHandler) GenerateOAuthURL(discordUserID string) string {
	state := h.generateState(discordUserID)

	params := url.Values{}
	params.Set("client_id", h.config.ClientID)
	params.Set("redirect_uri", h.config.RedirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "identify")
	params.Set("state", state)

	return fmt.Sprintf("%s?%s", discordOAuthBase, params.Encode())
}

// generateState creates an HMAC-signed state parameter containing discord user ID and timestamp.
func (h *LinkHandler) generateState(discordUserID string) string {
	timestamp := time.Now().Unix()
	data := fmt.Sprintf("%s:%d", discordUserID, timestamp)

	mac := hmac.New(sha256.New, []byte(h.config.StateSecret))
	mac.Write([]byte(data))
	signature := hex.EncodeToString(mac.Sum(nil))

	return base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", data, signature)))
}

// verifyState verifies the HMAC-signed state parameter and returns the discord user ID.
func (h *LinkHandler) verifyState(state string) (string, error) {
	decoded, err := base64.URLEncoding.DecodeString(state)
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

	// Verify signature
	data := fmt.Sprintf("%s:%s", discordUserID, timestamp)
	mac := hmac.New(sha256.New, []byte(h.config.StateSecret))
	mac.Write([]byte(data))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return "", fmt.Errorf("invalid state signature")
	}

	// Check timestamp validity
	var ts int64
	if _, err := fmt.Sscanf(timestamp, "%d", &ts); err != nil {
		return "", fmt.Errorf("invalid timestamp: %w", err)
	}

	if time.Since(time.Unix(ts, 0)) > stateValidityPeriod {
		return "", fmt.Errorf("state expired")
	}

	return discordUserID, nil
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
	discordUserID, err := h.verifyState(state)
	if err != nil {
		h.logger.Warn("state verification failed", "error", err)
		h.redirectToError(w, r, "Invalid or expired session")
		return
	}

	h.logger.Info("processing OAuth callback", "discord_user_id", discordUserID, "code_length", len(code))

	// Call AGS PlatformTokenGrant with the Discord auth code
	h.logger.Info("calling PlatformTokenGrant", "platform", platformIDDiscord)
	result, err := h.iamClient.PlatformTokenGrant(ctx, platformIDDiscord, code, false)
	if err != nil {
		h.logger.Error("PlatformTokenGrant failed", "error", err, "error_type", fmt.Sprintf("%T", err))
		h.redirectToError(w, r, "Failed to verify Discord account. Please ensure Discord platform is configured in AGS.")
		return
	}
	h.logger.Info("PlatformTokenGrant completed", "success", result.Success, "has_linking_token", result.LinkingToken != "")

	if result.Success {
		// Discord is already linked to an AGS account
		h.logger.Info("Discord already linked", "discord_user_id", discordUserID)
		displayName := ""
		userID := ""
		if result.Token != nil {
			displayName = result.Token.DisplayName
			userID = result.Token.UserID
		}

		// Check if the user's email is verified
		if userID != "" {
			user, err := h.iamClient.GetUserByID(ctx, userID)
			if err != nil {
				h.logger.Warn("failed to get user info for verification check", "error", err, "user_id", userID)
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
				h.redirectToVerifyEmail(w, r, userID, email, discordUserID, displayName)
				return
			}
		}

		h.redirectToAlreadyLinked(w, r, discordUserID, displayName, userID)
		return
	}

	// Discord is not linked - redirect to connect page with linking token
	h.logger.Info("Discord not linked, redirecting to connect page",
		"discord_user_id", discordUserID,
		"has_linking_token", result.LinkingToken != "")

	h.redirectToConnect(w, r, result.LinkingToken, discordUserID)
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
	successURL := fmt.Sprintf("%s/link/success?discord_id=%s&display_name=%s",
		h.config.BasePath,
		url.QueryEscape(discordUserID),
		url.QueryEscape(displayName),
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
