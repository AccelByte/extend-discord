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

type partyQueryService interface {
	AdminQueryPartiesShort(params *party.AdminQueryPartiesParams) (*sessionclientmodels.ApimodelsPartyQueryResponse, error)
}

// SessionClient wraps the AGS Session SDK for creating game sessions and querying parties.
type SessionClient struct {
	gameSessionService    *session.GameSessionService
	partyService          *session.PartyService
	partyQuery            partyQueryService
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
		partyQuery:            partyService,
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

// CheckPartyExists checks if a party still exists and is active in AGS.
func (c *SessionClient) CheckPartyExists(ctx context.Context, partyID string) (bool, error) {
	namespace := os.Getenv("AB_NAMESPACE")

	params := &party.AdminQueryPartiesParams{
		Namespace: namespace,
		PartyID:   &partyID,
		Context:   ctx,
	}

	response, err := c.partyQuery.AdminQueryPartiesShort(params)
	if err != nil {
		return false, fmt.Errorf("query party %s: %w", partyID, err)
	}

	if response == nil || len(response.Data) == 0 {
		return false, nil
	}

	p := response.Data[0]
	return p.IsActive != nil && *p.IsActive, nil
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

// JoinPartyAsUser joins a user to a party using an explicit user access token.
func (c *SessionClient) JoinPartyAsUser(ctx context.Context, partyID, accessToken string) error {
	if accessToken == "" {
		return fmt.Errorf("access token is required")
	}
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	params := &party.PublicPartyJoinParams{
		Namespace: namespace,
		PartyID:   partyID,
	}
	params.Context = ctx
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	if _, err := c.partyService.PublicPartyJoinShort(params); err != nil {
		return fmt.Errorf("join party: %w", err)
	}
	return nil
}

// LeavePartyAsUser leaves a party using an explicit user access token.
func (c *SessionClient) LeavePartyAsUser(ctx context.Context, partyID, accessToken string) error {
	if accessToken == "" {
		return fmt.Errorf("access token is required")
	}
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	params := &party.PublicPartyLeaveParams{
		Namespace: namespace,
		PartyID:   partyID,
	}
	params.Context = ctx
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	if err := c.partyService.PublicPartyLeaveShort(params); err != nil {
		return fmt.Errorf("leave party: %w", err)
	}
	return nil
}

// KickPartyMemberAsUser kicks a party member using an explicit user access token.
func (c *SessionClient) KickPartyMemberAsUser(ctx context.Context, partyID, targetUserID, accessToken string) error {
	if accessToken == "" {
		return fmt.Errorf("access token is required")
	}
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}
	if targetUserID == "" {
		return fmt.Errorf("target user ID is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	params := &party.PublicPartyKickParams{
		Namespace: namespace,
		PartyID:   partyID,
		UserID:    targetUserID,
	}
	params.Context = ctx
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	if _, err := c.partyService.PublicPartyKickShort(params); err != nil {
		return fmt.Errorf("kick party member: %w", err)
	}
	return nil
}

// GetCurrentPartyAsUser queries the caller's current joined party with a user access token.
func (c *SessionClient) GetCurrentPartyAsUser(
	ctx context.Context,
	accessToken string,
) (*sessionclientmodels.ApimodelsPartySessionResponse, error) {
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	status := "JOINED"
	params := &party.PublicQueryMyPartiesParams{
		Namespace: namespace,
		Status:    &status,
	}
	params.Context = ctx
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	resp, err := c.partyService.PublicQueryMyPartiesShort(params)
	if err != nil {
		return nil, fmt.Errorf("query my parties: %w", err)
	}
	if resp == nil || len(resp.Data) == 0 {
		return nil, nil
	}
	for _, p := range resp.Data {
		if p != nil && p.ID != nil && p.IsActive != nil && *p.IsActive {
			return p, nil
		}
	}
	return nil, nil
}

// EnsurePartyJoinCodeAsUser ensures party join code exists and returns it.
func (c *SessionClient) EnsurePartyJoinCodeAsUser(
	ctx context.Context,
	partyID string,
	accessToken string,
) (string, error) {
	if accessToken == "" {
		return "", fmt.Errorf("access token is required")
	}
	if partyID == "" {
		return "", fmt.Errorf("party ID is required")
	}

	namespace := os.Getenv("AB_NAMESPACE")
	getParams := &party.PublicGetPartyParams{
		Namespace: namespace,
		PartyID:   partyID,
	}
	getParams.Context = ctx
	getParams.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	current, err := c.partyService.PublicGetPartyShort(getParams)
	if err != nil {
		return "", fmt.Errorf("get party: %w", err)
	}
	if current != nil && current.Code != nil && *current.Code != "" {
		return *current.Code, nil
	}

	genParams := &party.PublicGeneratePartyCodeParams{
		Namespace: namespace,
		PartyID:   partyID,
	}
	genParams.Context = ctx
	genParams.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	updated, err := c.partyService.PublicGeneratePartyCodeShort(genParams)
	if err != nil {
		return "", fmt.Errorf("generate party code: %w", err)
	}
	if updated == nil || updated.Code == nil || *updated.Code == "" {
		return "", fmt.Errorf("party join code is empty")
	}
	return *updated.Code, nil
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
