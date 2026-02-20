// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package ags

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/o_auth2_0_v4"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/users"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/users_v4"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/iam"
)

// ErrNotLinked indicates the platform account is not linked to any AGS account.
var ErrNotLinked = errors.New("platform account not linked")

// PlatformTokenResult contains the result of a platform token grant.
type PlatformTokenResult struct {
	// Success indicates if the platform account is already linked.
	Success bool
	// Token contains the access token if already linked.
	Token *iamclientmodels.OauthmodelTokenResponseV3
	// LinkingToken is provided when the platform is not linked.
	LinkingToken string
	// Error from the response if not linked.
	ErrorResponse *iamclientmodels.OauthmodelErrorResponse
}

// IAMClient provides methods for AGS IAM account linking operations.
type IAMClient struct {
	oAuth20v4Service *iam.OAuth20v4Service
	usersV4Service   *iam.UsersV4Service
	usersService     *iam.UsersService
	configRepo       repository.ConfigRepository
}

// NewIAMClient creates a new IAM client for account linking operations.
func NewIAMClient(
	tokenRepo repository.TokenRepository,
	configRepo repository.ConfigRepository,
) *IAMClient {
	client := factory.NewIamClient(configRepo)
	if client == nil {
		panic("failed to create IAM client - check AB_BASE_URL, AB_CLIENT_ID, AB_CLIENT_SECRET")
	}

	oAuth20v4Service := &iam.OAuth20v4Service{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	usersV4Service := &iam.UsersV4Service{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	usersService := &iam.UsersService{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	return &IAMClient{
		oAuth20v4Service: oAuth20v4Service,
		usersV4Service:   usersV4Service,
		usersService:     usersService,
		configRepo:       configRepo,
	}
}

// PlatformTokenGrant checks if a platform account is linked to an AGS account.
// If linked, returns the token. If not linked, returns a linking token for subsequent operations.
//
// For Discord: platformToken should be the OAuth authorization code from Discord.
func (c *IAMClient) PlatformTokenGrant(
	ctx context.Context,
	platformID string,
	platformToken string,
	createHeadless bool,
) (result *PlatformTokenResult, err error) {
	// Recover from SDK panics
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("SDK panic: %v", r)
			result = nil
		}
	}()

	if c.oAuth20v4Service == nil {
		return nil, errors.New("OAuth20v4Service is not initialized")
	}
	if c.oAuth20v4Service.Client == nil {
		return nil, errors.New("OAuth20v4Service.Client is not initialized")
	}
	if c.oAuth20v4Service.ConfigRepository == nil {
		return nil, errors.New("OAuth20v4Service.ConfigRepository is not initialized")
	}

	params := o_auth2_0_v4.NewPlatformTokenGrantV4Params()
	params.Context = ctx
	params.PlatformID = platformID
	params.PlatformToken = &platformToken
	params.CreateHeadless = &createHeadless

	sdkResult, sdkErr := c.oAuth20v4Service.PlatformTokenGrantV4Short(params)
	if sdkErr != nil {
		// Check if this is a "not linked" error with linking token (can be 400 or 401)
		var badRequestErr *o_auth2_0_v4.PlatformTokenGrantV4BadRequest
		if errors.As(sdkErr, &badRequestErr) && badRequestErr.Payload != nil {
			if badRequestErr.Payload.LinkingToken != "" {
				return &PlatformTokenResult{
					Success:       false,
					LinkingToken:  badRequestErr.Payload.LinkingToken,
					ErrorResponse: badRequestErr.Payload,
				}, nil
			}
		}

		// Also check for Unauthorized (401) which AGS returns for "platform_not_linked"
		var unauthorizedErr *o_auth2_0_v4.PlatformTokenGrantV4Unauthorized
		if errors.As(sdkErr, &unauthorizedErr) && unauthorizedErr.Payload != nil {
			if unauthorizedErr.Payload.LinkingToken != "" {
				return &PlatformTokenResult{
					Success:       false,
					LinkingToken:  unauthorizedErr.Payload.LinkingToken,
					ErrorResponse: unauthorizedErr.Payload,
				}, nil
			}
		}

		return nil, sdkErr
	}

	return &PlatformTokenResult{
		Success: true,
		Token:   sdkResult,
	}, nil
}

// RefreshUserToken exchanges a refresh token for a new user access token.
func (c *IAMClient) RefreshUserToken(
	ctx context.Context,
	refreshToken string,
) (*iamclientmodels.OauthmodelTokenWithDeviceCookieResponseV3, error) {
	if refreshToken == "" {
		return nil, errors.New("refresh token is required")
	}
	if c.oAuth20v4Service == nil {
		return nil, errors.New("OAuth20v4Service is not initialized")
	}

	params := o_auth2_0_v4.NewTokenGrantV4Params()
	params.Context = ctx
	params.GrantType = o_auth2_0_v4.TokenGrantV4RefreshTokenConstant
	params.RefreshToken = &refreshToken
	// For refresh flow use client basic-auth identity and inherit original scopes.
	// Sending explicit scope/client_id can trigger access_denied on some IAM setups.
	params.ClientID = nil
	params.Scope = nil

	return c.oAuth20v4Service.TokenGrantV4Short(params)
}

// AuthenticationWithPlatformLink authenticates an existing user and links the platform.
// The linkingToken is obtained from PlatformTokenGrant when the platform is not yet linked.
func (c *IAMClient) AuthenticationWithPlatformLink(
	ctx context.Context,
	username string,
	password string,
	linkingToken string,
) (*iamclientmodels.OauthmodelTokenResponseV3, error) {
	clientID := c.configRepo.GetClientId()

	params := o_auth2_0_v4.NewAuthenticationWithPlatformLinkV4Params()
	params.Context = ctx
	params.Username = username
	params.Password = password
	params.LinkingToken = linkingToken
	params.ClientID = clientID

	return c.oAuth20v4Service.AuthenticationWithPlatformLinkV4Short(params)
}

// RegisterUserRequest contains the data for user registration.
type RegisterUserRequest struct {
	Email             string
	Password          string
	Username          string
	UniqueDisplayName string
	Country           string
	DateOfBirth       string // YYYY-MM-DD format
}

// RegisterUser creates a new user account with email and password.
func (c *IAMClient) RegisterUser(
	ctx context.Context,
	req *RegisterUserRequest,
) (*iamclientmodels.AccountCreateUserResponseV4, error) {
	if c.usersV4Service == nil {
		return nil, errors.New("UsersV4Service is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return nil, errors.New("AB_NAMESPACE environment variable is not set")
	}

	authType := "EMAILPASSWD"

	body := &iamclientmodels.AccountCreateUserRequestV4{
		AuthType:          &authType,
		EmailAddress:      &req.Email,
		Password:          req.Password,
		Username:          &req.Username,
		UniqueDisplayName: req.UniqueDisplayName,
		Country:           &req.Country,
		DateOfBirth:       req.DateOfBirth,
	}

	params := users_v4.NewPublicCreateUserV4Params()
	params.Context = ctx
	params.Namespace = namespace
	params.Body = body

	return c.usersV4Service.PublicCreateUserV4Short(params)
}

// SendVerificationCode sends an email verification code to the user.
func (c *IAMClient) SendVerificationCode(
	ctx context.Context,
	userID string,
	email string,
) error {
	if c.usersService == nil {
		return errors.New("UsersService is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return errors.New("AB_NAMESPACE environment variable is not set")
	}

	context := "UserAccountRegistration"
	body := &iamclientmodels.ModelSendVerificationCodeRequestV3{
		EmailAddress: &email,
		Context:      context,
	}

	params := users.NewAdminSendVerificationCodeV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID
	params.Body = body

	return c.usersService.AdminSendVerificationCodeV3Short(params)
}

// VerifyUserEmail verifies the user's email with the provided code.
func (c *IAMClient) VerifyUserEmail(
	ctx context.Context,
	userID string,
	code string,
) error {
	if c.usersService == nil {
		return errors.New("UsersService is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return errors.New("AB_NAMESPACE environment variable is not set")
	}

	contactType := "email"
	languageTag := "en"
	validateOnly := false
	body := &iamclientmodels.ModelUserVerificationRequest{
		Code:         &code,
		ContactType:  &contactType,
		LanguageTag:  &languageTag,
		ValidateOnly: &validateOnly,
	}

	params := users.NewAdminVerifyAccountV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID
	params.Body = body

	return c.usersService.AdminVerifyAccountV3Short(params)
}

// GetUserByID fetches a user by their AGS user ID.
func (c *IAMClient) GetUserByID(
	ctx context.Context,
	userID string,
) (*iamclientmodels.ModelUserResponseV3, error) {
	if c.usersService == nil {
		return nil, errors.New("UsersService is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return nil, errors.New("AB_NAMESPACE environment variable is not set")
	}

	params := users.NewAdminGetUserByUserIDV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID

	return c.usersService.AdminGetUserByUserIDV3Short(params)
}

func (c *IAMClient) GetUserByPlatformUserID(
	ctx context.Context,
	platformID string,
	platformUserID string,
) (*iamclientmodels.ModelUserResponseV3, error) {
	if c.usersService == nil {
		return nil, errors.New("UsersService is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return nil, errors.New("AB_NAMESPACE environment variable is not set")
	}

	params := users.NewAdminGetUserByPlatformUserIDV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.PlatformID = platformID
	params.PlatformUserID = platformUserID

	return c.usersService.AdminGetUserByPlatformUserIDV3Short(params)
}

// GetUserLinkedPlatforms fetches all linked platform accounts for a user.
func (c *IAMClient) GetUserLinkedPlatforms(
	ctx context.Context,
	userID string,
) ([]*iamclientmodels.AccountcommonUserLinkedPlatformV3, error) {
	if c.usersService == nil {
		return nil, errors.New("UsersService is not initialized")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return nil, errors.New("AB_NAMESPACE environment variable is not set")
	}

	params := users.NewAdminGetUserPlatformAccountsV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID

	resp, err := c.usersService.AdminGetUserPlatformAccountsV3Short(params)
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, nil
	}

	return resp.Data, nil
}

// GetUserDiscordID returns the Discord user ID if the user has linked their Discord account.
// Returns empty string if not linked.
func (c *IAMClient) GetUserDiscordID(ctx context.Context, userID string) (string, error) {
	platforms, err := c.GetUserLinkedPlatforms(ctx, userID)
	if err != nil {
		return "", err
	}

	for _, p := range platforms {
		if p != nil && p.PlatformID == "discord" {
			if p.PlatformUserID != "" {
				return p.PlatformUserID, nil
			}
		}
	}

	return "", nil
}
