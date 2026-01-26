// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"extend-discord/pkg/ags"
	"extend-discord/pkg/rolesync"
)

const verificationTokenMaxAge = 30 * time.Minute

// FeatureFlags holds feature flags served to the frontend.
type FeatureFlags struct {
	UsernameRequired bool `json:"usernameRequired"`
}

// LinkAPIHandler handles the account linking API endpoints.
type LinkAPIHandler struct {
	iamClient    *ags.IAMClient
	roleSync     *rolesync.Service
	logger       *slog.Logger
	featureFlags FeatureFlags
	stateSecret  string
}

// NewLinkAPIHandler creates a new link API handler.
func NewLinkAPIHandler(iamClient *ags.IAMClient, roleSync *rolesync.Service, logger *slog.Logger, stateSecret string) *LinkAPIHandler {
	return &LinkAPIHandler{
		iamClient:   iamClient,
		roleSync:    roleSync,
		logger:      logger,
		stateSecret: stateSecret,
		featureFlags: FeatureFlags{
			UsernameRequired: strings.ToLower(os.Getenv("REGISTRATION_USERNAME_REQUIRED")) == "true",
		},
	}
}

// HandleConfig handles GET /discord/link/api/config.
// Returns feature flags for the frontend.
func (h *LinkAPIHandler) HandleConfig(w http.ResponseWriter, r *http.Request) {
	h.sendJSON(w, http.StatusOK, h.featureFlags)
}

// RegisterRequest is the request body for creating a new account and linking.
type RegisterRequest struct {
	Email             string `json:"email"`
	Password          string `json:"password"`
	Username          string `json:"username"`
	UniqueDisplayName string `json:"uniqueDisplayName"`
	Country           string `json:"country"`
	DateOfBirth       string `json:"dateOfBirth"` // YYYY-MM-DD format
	LinkingToken      string `json:"linkingToken"`
	DiscordID         string `json:"discordId"`
}

// LoginRequest is the request body for login and link.
type LoginRequest struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	LinkingToken string `json:"linkingToken"`
	DiscordID    string `json:"discordId"`
}

// LinkResponse is the response for successful linking.
type LinkResponse struct {
	Success           bool   `json:"success"`
	UserID            string `json:"userId,omitempty"`
	DisplayName       string `json:"displayName,omitempty"`
	Message           string `json:"message,omitempty"`
	NeedsVerification bool   `json:"needsVerification,omitempty"`
	Email             string `json:"email,omitempty"`
	VerificationToken string `json:"verificationToken,omitempty"`
}

// ErrorResponse is the response for errors.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// HandleRegister handles the POST /discord/link/api/register endpoint.
// Creates a new account with email/password and links the Discord account.
func (h *LinkAPIHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST is allowed")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode register request", "error", err)
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate required fields
	if req.Email == "" {
		h.sendError(w, http.StatusBadRequest, "missing_email", "Email is required")
		return
	}
	if req.Password == "" {
		h.sendError(w, http.StatusBadRequest, "missing_password", "Password is required")
		return
	}
	if req.Country == "" {
		h.sendError(w, http.StatusBadRequest, "missing_country", "Country is required")
		return
	}
	if req.LinkingToken == "" {
		h.sendError(w, http.StatusBadRequest, "missing_token", "linkingToken is required")
		return
	}

	ctx := r.Context()

	// Step 1: Register the user
	h.logger.Info("registering new user", "email", req.Email)

	regReq := &ags.RegisterUserRequest{
		Email:             req.Email,
		Password:          req.Password,
		Username:          req.Username,
		UniqueDisplayName: req.UniqueDisplayName,
		Country:           req.Country,
		DateOfBirth:       req.DateOfBirth,
	}

	_, err := h.iamClient.RegisterUser(ctx, regReq)
	if err != nil {
		h.logger.Error("failed to register user", "error", err)
		h.sendError(w, http.StatusBadRequest, "registration_failed", err.Error())
		return
	}

	h.logger.Info("user registered successfully, now linking Discord")

	// Step 2: Login and link Discord using the same credentials
	result, err := h.iamClient.AuthenticationWithPlatformLink(ctx, req.Email, req.Password, req.LinkingToken)
	if err != nil {
		h.logger.Error("failed to link Discord after registration", "error", err)
		h.sendError(w, http.StatusInternalServerError, "link_failed", "Account created but failed to link Discord. Please try logging in.")
		return
	}

	h.logger.Info("user registered and Discord linked", "user_id", result.UserID)
	h.syncRoles(ctx, req.DiscordID, result.UserID)

	// Check if the user's email is already verified
	needsVerification := false
	user, err := h.iamClient.GetUserByID(ctx, result.UserID)
	if err != nil {
		h.logger.Warn("failed to get user info for verification check", "error", err, "user_id", result.UserID)
		// Assume needs verification if we can't check
		needsVerification = true
	} else {
		needsVerification = user.EmailVerified == nil || !*user.EmailVerified
	}

	// Note: AGS automatically sends a verification code after registration,
	// so we don't need to call SendVerificationCode here.

	resp := LinkResponse{
		Success:           true,
		UserID:            result.UserID,
		DisplayName:       result.DisplayName,
		Message:           "Account created and Discord linked successfully",
		NeedsVerification: needsVerification,
		Email:             req.Email,
	}
	if needsVerification {
		resp.VerificationToken = GenerateSignedToken(h.stateSecret, result.UserID)
	}

	h.sendJSON(w, http.StatusOK, resp)
}

// HandleLogin handles the POST /discord/link/api/login endpoint.
// Authenticates an existing user and links their Discord account.
func (h *LinkAPIHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST is allowed")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode login request", "error", err)
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		h.sendError(w, http.StatusBadRequest, "missing_credentials", "Username and password are required")
		return
	}

	if req.LinkingToken == "" {
		h.sendError(w, http.StatusBadRequest, "missing_token", "linkingToken is required")
		return
	}

	h.logger.Info("authenticating user for platform link")

	result, err := h.iamClient.AuthenticationWithPlatformLink(r.Context(), req.Username, req.Password, req.LinkingToken)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
		// Don't reveal whether username exists (prevent enumeration)
		h.sendError(w, http.StatusUnauthorized, "auth_failed", "Invalid credentials or linking failed")
		return
	}

	h.logger.Info("user authenticated and Discord linked", "user_id", result.UserID)
	h.syncRoles(r.Context(), req.DiscordID, result.UserID)

	// Check if the user's email is already verified
	needsVerification := false
	user, err := h.iamClient.GetUserByID(r.Context(), result.UserID)
	if err != nil {
		h.logger.Warn("failed to get user info for verification check", "error", err, "user_id", result.UserID)
		needsVerification = true
	} else {
		needsVerification = user.EmailVerified == nil || !*user.EmailVerified
	}

	if needsVerification {
		if err := h.iamClient.SendVerificationCode(r.Context(), result.UserID, req.Username); err != nil {
			h.logger.Warn("failed to send verification code after login", "error", err, "user_id", result.UserID)
		}
	}

	resp := LinkResponse{
		Success:           true,
		UserID:            result.UserID,
		DisplayName:       result.DisplayName,
		Message:           "Login successful and Discord linked",
		NeedsVerification: needsVerification,
		Email:             req.Username,
	}
	if needsVerification {
		resp.VerificationToken = GenerateSignedToken(h.stateSecret, result.UserID)
	}

	h.sendJSON(w, http.StatusOK, resp)
}

// sendJSON sends a JSON response.
func (h *LinkAPIHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", "error", err)
	}
}

// sendError sends an error response.
func (h *LinkAPIHandler) sendError(w http.ResponseWriter, status int, errorCode, message string) {
	h.sendJSON(w, status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}

// SendVerificationCodeRequest is the request body for sending a verification code.
type SendVerificationCodeRequest struct {
	UserID            string `json:"userId"`
	Email             string `json:"email"`
	VerificationToken string `json:"verificationToken"`
}

// VerifyEmailRequest is the request body for verifying an email.
type VerifyEmailRequest struct {
	UserID            string `json:"userId"`
	Code              string `json:"code"`
	DiscordID         string `json:"discordId"`
	VerificationToken string `json:"verificationToken"`
}

// HandleSendVerificationCode handles POST /discord/link/api/send-verification-code.
func (h *LinkAPIHandler) HandleSendVerificationCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST is allowed")
		return
	}

	var req SendVerificationCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if req.UserID == "" || req.Email == "" {
		h.sendError(w, http.StatusBadRequest, "missing_fields", "userId and email are required")
		return
	}

	if req.VerificationToken == "" {
		h.sendError(w, http.StatusUnauthorized, "missing_token", "verificationToken is required")
		return
	}

	tokenUserID, err := VerifySignedToken(h.stateSecret, req.VerificationToken, verificationTokenMaxAge)
	if err != nil {
		h.logger.Warn("verification token invalid", "error", err)
		h.sendError(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired verification token")
		return
	}
	if tokenUserID != req.UserID {
		h.sendError(w, http.StatusUnauthorized, "token_mismatch", "Verification token does not match userId")
		return
	}

	if err := h.iamClient.SendVerificationCode(r.Context(), req.UserID, req.Email); err != nil {
		h.logger.Error("failed to send verification code", "error", err, "user_id", req.UserID)
		h.sendError(w, http.StatusInternalServerError, "send_failed", "Failed to send verification code")
		return
	}

	h.sendJSON(w, http.StatusOK, LinkResponse{
		Success: true,
		Message: "Verification code sent",
	})
}

// HandleVerifyEmail handles POST /discord/link/api/verify-email.
func (h *LinkAPIHandler) HandleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST is allowed")
		return
	}

	var req VerifyEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if req.UserID == "" || req.Code == "" {
		h.sendError(w, http.StatusBadRequest, "missing_fields", "userId and code are required")
		return
	}

	if req.VerificationToken == "" {
		h.sendError(w, http.StatusUnauthorized, "missing_token", "verificationToken is required")
		return
	}

	tokenUserID, err := VerifySignedToken(h.stateSecret, req.VerificationToken, verificationTokenMaxAge)
	if err != nil {
		h.logger.Warn("verification token invalid", "error", err)
		h.sendError(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired verification token")
		return
	}
	if tokenUserID != req.UserID {
		h.sendError(w, http.StatusUnauthorized, "token_mismatch", "Verification token does not match userId")
		return
	}

	if err := h.iamClient.VerifyUserEmail(r.Context(), req.UserID, req.Code); err != nil {
		h.logger.Error("failed to verify email", "error", err, "user_id", req.UserID)
		h.sendError(w, http.StatusBadRequest, "verification_failed", "Invalid or expired verification code")
		return
	}

	h.sendJSON(w, http.StatusOK, LinkResponse{
		Success: true,
		Message: "Email verified successfully",
	})
}

func (h *LinkAPIHandler) syncRoles(ctx context.Context, discordID, userID string) {
	if h.roleSync == nil {
		return
	}
	if discordID == "" || userID == "" {
		h.logger.Warn("skipping role sync due to missing IDs", "discord_id", discordID, "user_id", userID)
		return
	}

	_, err := h.roleSync.SyncUserRoles(ctx, userID, discordID)
	if err != nil {
		h.logger.Warn("role sync failed after linking", "error", err, "discord_id", discordID, "user_id", userID)
	}
}
