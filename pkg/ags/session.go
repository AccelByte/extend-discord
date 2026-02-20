// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package ags

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/session"
	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclient/game_session"
	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclient/party"
	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclient/session_storage"
	"github.com/AccelByte/accelbyte-go-sdk/session-sdk/pkg/sessionclientmodels"
	openapiclient "github.com/go-openapi/runtime/client"
)

// SessionClient wraps the AGS Session SDK for creating game sessions and querying parties.
type SessionClient struct {
	gameSessionService    *session.GameSessionService
	partyService          *session.PartyService
	sessionStorageService *session.SessionStorageService
}

// UserPartyInfo contains information about a user's party membership.
type UserPartyInfo struct {
	UserID    string   // AGS user ID
	PartyID   string   // Party ID, empty if not in party
	MemberIDs []string // All party member IDs (including the user)
}

// NewSessionClient creates a new session client.
func NewSessionClient(tokenRepo repository.TokenRepository, configRepo repository.ConfigRepository) *SessionClient {
	client := factory.NewSessionClient(configRepo)

	gameSessionService := &session.GameSessionService{
		Client:          client,
		TokenRepository: tokenRepo,
	}

	partyService := &session.PartyService{
		Client:          client,
		TokenRepository: tokenRepo,
	}

	sessionStorageService := &session.SessionStorageService{
		Client:          client,
		TokenRepository: tokenRepo,
	}

	return &SessionClient{
		gameSessionService:    gameSessionService,
		partyService:          partyService,
		sessionStorageService: sessionStorageService,
	}
}

// CreateVersusSession creates a 1v1 game session with two players.
// The configName is the session configuration template name from AGS Admin Portal.
// All session parameters (joinability, min/max players, autoJoin, etc.) are defined
// in the AGS Admin Portal template, so only the config name and teams are needed here.
func (c *SessionClient) CreateVersusSession(
	ctx context.Context,
	configName string,
	userIDs []string,
) (*sessionclientmodels.ApimodelsGameSessionResponse, error) {
	namespace := os.Getenv("AB_NAMESPACE")

	// Build two teams, each with one player
	teams := make([]*sessionclientmodels.ModelsTeam, 0, len(userIDs))
	for _, uid := range userIDs {
		teams = append(teams, &sessionclientmodels.ModelsTeam{
			UserIDs: []string{uid},
		})
	}

	body := &sessionclientmodels.ApimodelsCreateGameSessionRequest{
		ConfigurationName: &configName,
		Teams:             teams,
		AutoJoin:          true,
	}

	params := game_session.CreateGameSessionParams{
		Body:      body,
		Namespace: namespace,
		Context:   ctx,
	}

	return c.gameSessionService.CreateGameSessionShort(&params)
}

// GetUserPartyInfo queries AGS to check if a user is in an existing active party.
// Returns party info with PartyID empty if user is not in any party.
func (c *SessionClient) GetUserPartyInfo(ctx context.Context, userID string) (*UserPartyInfo, error) {
	namespace := os.Getenv("AB_NAMESPACE")
	memberStatus := "JOINED"

	params := &party.AdminQueryPartiesParams{
		Namespace:    namespace,
		MemberID:     &userID,
		MemberStatus: &memberStatus,
		Context:      ctx,
	}

	response, err := c.partyService.AdminQueryPartiesShort(params)
	if err != nil {
		return nil, fmt.Errorf("query parties: %w", err)
	}

	info := &UserPartyInfo{UserID: userID}

	// Check if user is in any active party
	if response != nil && len(response.Data) > 0 {
		// Take the first active party (user should only be in one)
		partySession := response.Data[0]
		if partySession.ID != nil && partySession.IsActive != nil && *partySession.IsActive {
			info.PartyID = *partySession.ID

			// Extract all member IDs from the party
			for _, member := range partySession.Members {
				if member.ID != nil && member.Status != nil && *member.Status == "JOINED" {
					info.MemberIDs = append(info.MemberIDs, *member.ID)
				}
			}
		}
	}

	return info, nil
}

// GetUsersPartyInfo queries party info for multiple users in parallel.
func (c *SessionClient) GetUsersPartyInfo(ctx context.Context, userIDs []string) (map[string]*UserPartyInfo, error) {
	results := make(map[string]*UserPartyInfo)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for _, uid := range userIDs {
		wg.Add(1)
		go func(userID string) {
			defer wg.Done()
			info, err := c.GetUserPartyInfo(ctx, userID)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = err
				return
			}
			if info != nil {
				results[userID] = info
			}
		}(uid)
	}

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return results, nil
}

// CreateMatchSession creates a game session with multiple teams.
// Teams can have multiple users each (for party-based teams) or single users (for solo teams).
func (c *SessionClient) CreateMatchSession(
	ctx context.Context,
	configName string,
	teams []*sessionclientmodels.ModelsTeam,
) (*sessionclientmodels.ApimodelsGameSessionResponse, error) {
	namespace := os.Getenv("AB_NAMESPACE")

	body := &sessionclientmodels.ApimodelsCreateGameSessionRequest{
		ConfigurationName: &configName,
		Teams:             teams,
		AutoJoin:          true,
	}

	params := game_session.CreateGameSessionParams{
		Body:      body,
		Namespace: namespace,
		Context:   ctx,
	}

	return c.gameSessionService.CreateGameSessionShort(&params)
}

// CreateParty creates an AGS Session Party with the given configuration template.
// The leaderID becomes the party leader.
func (c *SessionClient) CreateParty(
	ctx context.Context,
	configName string,
	leaderID string,
) (*sessionclientmodels.ApimodelsPartySessionResponse, error) {
	namespace := os.Getenv("AB_NAMESPACE")

	emptyStr := ""
	members := []*sessionclientmodels.ApimodelsRequestMember{
		{
			ID:             &leaderID,
			PlatformID:     &emptyStr,
			PlatformUserID: &emptyStr,
		},
	}

	body := &sessionclientmodels.ApimodelsCreatePartyRequest{
		ConfigurationName: &configName,
		Members:           members,
	}

	params := &party.PublicCreatePartyParams{
		Body:      body,
		Namespace: namespace,
	}
	params.Context = ctx

	return c.partyService.PublicCreatePartyShort(params)
}

// JoinPartyByCode joins a user to a party using the party's join code.
func (c *SessionClient) JoinPartyByCode(
	ctx context.Context,
	joinCode string,
) (*sessionclientmodels.ApimodelsPartySessionResponse, error) {
	namespace := os.Getenv("AB_NAMESPACE")

	body := &sessionclientmodels.ApimodelsJoinByCodeRequest{
		Code: &joinCode,
	}

	params := &party.PublicPartyJoinCodeParams{
		Body:      body,
		Namespace: namespace,
	}
	params.Context = ctx

	return c.partyService.PublicPartyJoinCodeShort(params)
}

// JoinPartyByCodeAsUser joins a user to a party using an explicit user access token.
func (c *SessionClient) JoinPartyByCodeAsUser(
	ctx context.Context,
	joinCode string,
	accessToken string,
) (*sessionclientmodels.ApimodelsPartySessionResponse, error) {
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	body := &sessionclientmodels.ApimodelsJoinByCodeRequest{
		Code: &joinCode,
	}

	params := &party.PublicPartyJoinCodeParams{
		Body:      body,
		Namespace: namespace,
	}
	params.Context = ctx
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	return c.partyService.PublicPartyJoinCodeShort(params)
}

// UpdatePartySessionStorage stores metadata in the party's session storage.
func (c *SessionClient) UpdatePartySessionStorage(
	ctx context.Context,
	partyID string,
	userID string,
	data map[string]interface{},
) error {
	namespace := os.Getenv("AB_NAMESPACE")

	params := &session_storage.PublicUpdateInsertPartySessionStorageParams{
		Body:      data,
		Namespace: namespace,
		PartyID:   partyID,
		UserID:    userID,
	}
	params.Context = ctx

	_, err := c.sessionStorageService.PublicUpdateInsertPartySessionStorageShort(params)
	return err
}
