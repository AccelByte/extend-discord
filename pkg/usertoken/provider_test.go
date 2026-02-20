package usertoken

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclient/o_auth2_0_v4"
	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
)

type fakeVault struct {
	stored            *StoredRefreshToken
	loadErr           error
	saveCalls         int
	lastSavedUserID   string
	lastSavedToken    string
	lastSavedExpires  int32
	deleteCalls       int
	lastDeletedUserID string
}

func (f *fakeVault) SaveRefreshToken(_ context.Context, userID, refreshToken string, refreshExpiresIn int32) error {
	f.saveCalls++
	f.lastSavedUserID = userID
	f.lastSavedToken = refreshToken
	f.lastSavedExpires = refreshExpiresIn
	f.stored = &StoredRefreshToken{
		RefreshToken:     refreshToken,
		RefreshExpiresAt: time.Unix(time.Now().Unix()+int64(refreshExpiresIn), 0),
	}
	return nil
}

func (f *fakeVault) LoadRefreshToken(_ context.Context, _ string) (*StoredRefreshToken, error) {
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	if f.stored == nil {
		return nil, ErrRefreshTokenNotFound
	}
	return f.stored, nil
}

func (f *fakeVault) DeleteRefreshToken(_ context.Context, userID string) error {
	f.deleteCalls++
	f.lastDeletedUserID = userID
	f.stored = nil
	return nil
}

type fakeRefresher struct {
	result      *iamclientmodels.OauthmodelTokenWithDeviceCookieResponseV3
	err         error
	lastRefresh string
}

func (f *fakeRefresher) RefreshUserToken(_ context.Context, refreshToken string) (*iamclientmodels.OauthmodelTokenWithDeviceCookieResponseV3, error) {
	f.lastRefresh = refreshToken
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestProviderGetAccessTokenForUser_AuthRequiredWhenNoStoredToken(t *testing.T) {
	t.Parallel()

	provider := NewProvider(&fakeVault{}, &fakeRefresher{})
	_, err := provider.GetAccessTokenForUser(context.Background(), "user-1")
	if !errors.Is(err, ErrUserAuthRequired) {
		t.Fatalf("GetAccessTokenForUser() error = %v, want ErrUserAuthRequired", err)
	}
}

func TestProviderGetAccessTokenForUser_RefreshAndRotate(t *testing.T) {
	t.Parallel()

	accessToken := "new-access-token"
	vault := &fakeVault{stored: &StoredRefreshToken{RefreshToken: "old-refresh-token"}}
	refresher := &fakeRefresher{result: &iamclientmodels.OauthmodelTokenWithDeviceCookieResponseV3{
		AccessToken:      &accessToken,
		RefreshToken:     "new-refresh-token",
		RefreshExpiresIn: 7200,
	}}

	provider := NewProvider(vault, refresher)
	gotToken, err := provider.GetAccessTokenForUser(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetAccessTokenForUser() error = %v", err)
	}
	if gotToken != accessToken {
		t.Fatalf("GetAccessTokenForUser() got token = %q, want %q", gotToken, accessToken)
	}
	if refresher.lastRefresh != "old-refresh-token" {
		t.Fatalf("refresher received refresh token = %q, want %q", refresher.lastRefresh, "old-refresh-token")
	}
	if vault.saveCalls != 1 {
		t.Fatalf("vault SaveRefreshToken() calls = %d, want 1", vault.saveCalls)
	}
	if vault.lastSavedToken != "new-refresh-token" {
		t.Fatalf("vault saved refresh token = %q, want %q", vault.lastSavedToken, "new-refresh-token")
	}
}

func TestProviderGetAccessTokenForUser_InvalidRefreshRequiresRelink(t *testing.T) {
	t.Parallel()

	errType := "invalid_grant"
	vault := &fakeVault{stored: &StoredRefreshToken{RefreshToken: "expired-refresh-token"}}
	refresher := &fakeRefresher{err: &o_auth2_0_v4.TokenGrantV4BadRequest{
		Payload: &iamclientmodels.OauthmodelErrorResponse{Error: &errType},
	}}

	provider := NewProvider(vault, refresher)
	_, err := provider.GetAccessTokenForUser(context.Background(), "user-1")
	if !errors.Is(err, ErrUserAuthRequired) {
		t.Fatalf("GetAccessTokenForUser() error = %v, want ErrUserAuthRequired", err)
	}
	if vault.deleteCalls != 1 {
		t.Fatalf("vault DeleteRefreshToken() calls = %d, want 1", vault.deleteCalls)
	}
	if vault.lastDeletedUserID != "user-1" {
		t.Fatalf("vault DeleteRefreshToken() userID = %q, want %q", vault.lastDeletedUserID, "user-1")
	}
}

func TestProviderGetAccessTokenForUser_AccessDeniedRequiresRelink(t *testing.T) {
	t.Parallel()

	errType := "access_denied"
	vault := &fakeVault{stored: &StoredRefreshToken{RefreshToken: "refresh-token"}}
	refresher := &fakeRefresher{err: &o_auth2_0_v4.TokenGrantV4BadRequest{
		Payload: &iamclientmodels.OauthmodelErrorResponse{Error: &errType},
	}}

	provider := NewProvider(vault, refresher)
	_, err := provider.GetAccessTokenForUser(context.Background(), "user-1")
	if !errors.Is(err, ErrUserAuthRequired) {
		t.Fatalf("GetAccessTokenForUser() error = %v, want ErrUserAuthRequired", err)
	}
	if vault.deleteCalls != 1 {
		t.Fatalf("vault DeleteRefreshToken() calls = %d, want 1", vault.deleteCalls)
	}
}

func TestProviderGetAccessTokenForUser_PropagatesNonAuthError(t *testing.T) {
	t.Parallel()

	vault := &fakeVault{stored: &StoredRefreshToken{RefreshToken: "refresh-token"}}
	refresher := &fakeRefresher{err: fmt.Errorf("upstream timeout")}

	provider := NewProvider(vault, refresher)
	_, err := provider.GetAccessTokenForUser(context.Background(), "user-1")
	if err == nil {
		t.Fatal("GetAccessTokenForUser() expected error, got nil")
	}
	if errors.Is(err, ErrUserAuthRequired) {
		t.Fatalf("GetAccessTokenForUser() error = %v, should not be ErrUserAuthRequired", err)
	}
	if vault.deleteCalls != 0 {
		t.Fatalf("vault DeleteRefreshToken() calls = %d, want 0", vault.deleteCalls)
	}
}
