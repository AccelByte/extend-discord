// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package admin

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/o_auth2_0"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/users"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/iam"
)

// userTokenRepository is a simple token repository that holds a user's access token.
type userTokenRepository struct {
	accessToken string
}

func (r *userTokenRepository) Store(_ interface{}) error {
	return nil
}

func (r *userTokenRepository) GetToken() (*iamclientmodels.OauthmodelTokenResponseV3, error) {
	return &iamclientmodels.OauthmodelTokenResponseV3{
		AccessToken: &r.accessToken,
	}, nil
}

func (r *userTokenRepository) RemoveToken() error {
	r.accessToken = ""
	return nil
}

func (r *userTokenRepository) TokenIssuedTimeUTC() time.Time {
	return time.Now()
}

// AuthService handles admin authentication logic.
type AuthService struct {
	oAuth20Service *iam.OAuth20Service
	usersService   *iam.UsersService
	configRepo     repository.ConfigRepository
	adminRoleID    string
	authDisabled   bool
}

// NewAuthService creates a new auth service for admin authentication.
func NewAuthService(
	tokenRepo repository.TokenRepository,
	configRepo repository.ConfigRepository,
) *AuthService {
	client := factory.NewIamClient(configRepo)

	oAuth20Service := &iam.OAuth20Service{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	usersService := &iam.UsersService{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	return &AuthService{
		oAuth20Service: oAuth20Service,
		usersService:   usersService,
		configRepo:     configRepo,
		adminRoleID:    os.Getenv("STUDIO_ADMIN_ROLE_ID"),
		authDisabled:   os.Getenv("ADMIN_AUTH_DISABLED") == "true",
	}
}

// IsAuthDisabled returns true if admin auth is disabled (for local development).
func (s *AuthService) IsAuthDisabled() bool {
	return s.authDisabled
}

// GetAccessTokenFromCookie extracts the access_token from the request cookies.
func GetAccessTokenFromCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}

// ValidateToken validates the access token and returns the token claims.
func (s *AuthService) ValidateToken(ctx context.Context, token string) (*iamclientmodels.OauthmodelTokenResponseV3, error) {
	params := o_auth2_0.NewVerifyTokenV3Params()
	params.Context = ctx
	params.Token = token

	result, err := s.oAuth20Service.VerifyTokenV3Short(params)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetMyUser fetches the user's own info using their access token.
// This uses the PublicGetMyUserV3 endpoint which allows users to get their own data.
func (s *AuthService) GetMyUser(ctx context.Context, accessToken string) (*iamclientmodels.ModelUserResponseV3, error) {
	// Create a temporary token repository with the user's token
	userTokenRepo := &userTokenRepository{accessToken: accessToken}

	// Create a users service with the user's token
	userService := &iam.UsersService{
		Client:           factory.NewIamClient(s.configRepo),
		ConfigRepository: s.configRepo,
		TokenRepository:  userTokenRepo,
	}

	params := users.NewPublicGetMyUserV3Params()
	params.Context = ctx

	return userService.PublicGetMyUserV3Short(params)
}

// HasAdminRole checks if the user has the required admin role in the configured namespace.
// It first looks for an exact namespace match, then falls back to wildcard "*" namespace.
func (s *AuthService) HasAdminRole(user *iamclientmodels.ModelUserResponseV3) bool {
	if s.adminRoleID == "" {
		// If no role ID is configured, deny access
		return false
	}

	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return false
	}

	if user.NamespaceRoles == nil {
		return false
	}

	// First pass: look for exact namespace match or a namespace prefix that
	// scopes the configured namespace, such as "game-" matching "game-dev".
	for _, nsRole := range user.NamespaceRoles {
		if nsRole.Namespace != nil && matchesNamespace(namespace, *nsRole.Namespace) {
			if nsRole.RoleID != nil && *nsRole.RoleID == s.adminRoleID {
				return true
			}
		}
	}

	// Second pass: fallback to wildcard "*" namespace
	for _, nsRole := range user.NamespaceRoles {
		if nsRole.Namespace != nil && *nsRole.Namespace == "*" {
			if nsRole.RoleID != nil && *nsRole.RoleID == s.adminRoleID {
				return true
			}
		}
	}

	return false
}

func matchesNamespace(configuredNamespace, roleNamespace string) bool {
	if roleNamespace == configuredNamespace {
		return true
	}

	return strings.HasPrefix(configuredNamespace, roleNamespace)
}

// CheckAuth performs the full authentication check.
// Returns the authenticated user or an error with the reason.
func (s *AuthService) CheckAuth(ctx context.Context, r *http.Request) (*AuthCheckResponse, error) {
	// Dev bypass
	if s.authDisabled {
		return &AuthCheckResponse{
			Authenticated: true,
			User: &User{
				UserID:       "dev-user-id",
				DisplayName:  "Local Dev Admin",
				EmailAddress: "dev@localhost",
			},
		}, nil
	}

	// Get token from cookie
	token, err := GetAccessTokenFromCookie(r)
	if err != nil {
		return &AuthCheckResponse{
			Authenticated: false,
			Reason:        ReasonNotLoggedIn,
			Message:       "Please log in to the AccelByte Admin Portal",
			LoginURL:      s.getLoginURL(),
		}, nil
	}

	// Validate token
	tokenInfo, err := s.ValidateToken(ctx, token)
	if err != nil {
		return &AuthCheckResponse{
			Authenticated: false,
			Reason:        ReasonNotLoggedIn,
			Message:       "Session expired. Please log in again.",
			LoginURL:      s.getLoginURL(),
		}, nil
	}

	if tokenInfo.UserID == "" {
		return &AuthCheckResponse{
			Authenticated: false,
			Reason:        ReasonNotLoggedIn,
			Message:       "Invalid token",
			LoginURL:      s.getLoginURL(),
		}, nil
	}

	// Get user info using their own token
	user, err := s.GetMyUser(ctx, token)
	if err != nil {
		return &AuthCheckResponse{
			Authenticated: false,
			Reason:        ReasonNotLoggedIn,
			Message:       "Failed to get user information",
			LoginURL:      s.getLoginURL(),
		}, nil
	}

	// Check admin role
	if !s.HasAdminRole(user) {
		return &AuthCheckResponse{
			Authenticated: false,
			Reason:        ReasonNoPermission,
			Message:       "You do not have the Studio Admin role required to access this page",
		}, nil
	}

	// Success
	displayName := ""
	if user.DisplayName != nil {
		displayName = *user.DisplayName
	}
	email := ""
	if user.EmailAddress != nil {
		email = *user.EmailAddress
	}

	return &AuthCheckResponse{
		Authenticated: true,
		User: &User{
			UserID:       tokenInfo.UserID,
			DisplayName:  displayName,
			EmailAddress: email,
		},
	}, nil
}

func (s *AuthService) getLoginURL() string {
	baseURL := os.Getenv("AB_BASE_URL")
	if baseURL == "" {
		return "https://prod.gamingservices.accelbyte.io/admin/"
	}

	return strings.TrimSuffix(baseURL, "/") + "/admin/"
}
