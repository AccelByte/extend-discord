package usertoken

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/o_auth2_0_v4"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
)

// UserTokenRefresher performs AGS refresh-token exchange.
type UserTokenRefresher interface {
	RefreshUserToken(ctx context.Context, refreshToken string) (*iamclientmodels.OauthmodelTokenWithDeviceCookieResponseV3, error)
}

// Provider fetches user-scoped AGS access tokens from stored refresh tokens.
type Provider struct {
	vault     RefreshTokenVault
	refresher UserTokenRefresher
}

func NewProvider(vault RefreshTokenVault, refresher UserTokenRefresher) *Provider {
	return &Provider{vault: vault, refresher: refresher}
}

func (p *Provider) GetAccessTokenForUser(ctx context.Context, userID string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("user ID is required")
	}
	if p.vault == nil || p.refresher == nil {
		return "", fmt.Errorf("provider is not configured")
	}

	stored, err := p.vault.LoadRefreshToken(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			return "", ErrUserAuthRequired
		}
		return "", err
	}
	if stored == nil || stored.RefreshToken == "" {
		return "", ErrUserAuthRequired
	}

	response, err := p.refresher.RefreshUserToken(ctx, stored.RefreshToken)
	if err != nil {
		if isInvalidRefreshTokenError(err) {
			_ = p.vault.DeleteRefreshToken(ctx, userID)
			return "", ErrUserAuthRequired
		}
		return "", err
	}

	if response == nil || response.AccessToken == nil || *response.AccessToken == "" {
		return "", fmt.Errorf("missing access token in refresh response")
	}

	if response.RefreshToken != "" && response.RefreshToken != stored.RefreshToken {
		if err = p.vault.SaveRefreshToken(ctx, userID, response.RefreshToken, response.RefreshExpiresIn); err != nil {
			return "", err
		}
	}

	return *response.AccessToken, nil
}

func (p *Provider) SaveRefreshToken(ctx context.Context, userID, refreshToken string, refreshExpiresIn int32) error {
	if p.vault == nil {
		return fmt.Errorf("provider vault is not configured")
	}
	return p.vault.SaveRefreshToken(ctx, userID, refreshToken, refreshExpiresIn)
}

func isInvalidRefreshTokenError(err error) bool {
	var badRequest *o_auth2_0_v4.TokenGrantV4BadRequest
	if errors.As(err, &badRequest) {
		return hasInvalidGrantError(badRequest.Payload)
	}

	var unauthorized *o_auth2_0_v4.TokenGrantV4Unauthorized
	if errors.As(err, &unauthorized) {
		return hasInvalidGrantError(unauthorized.Payload)
	}

	return false
}

func hasInvalidGrantError(payload *iamclientmodels.OauthmodelErrorResponse) bool {
	if payload == nil || payload.Error == nil {
		return false
	}

	errType := strings.ToLower(*payload.Error)
	if errType == "invalid_grant" || errType == "invalid_token" || errType == "access_denied" {
		return true
	}

	errDesc := strings.ToLower(payload.ErrorDescription)
	return strings.Contains(errDesc, "refresh") && strings.Contains(errDesc, "invalid")
}
