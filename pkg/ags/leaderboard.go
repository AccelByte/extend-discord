// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package ags

import (
	"context"

	"github.com/AccelByte/accelbyte-go-sdk/leaderboard-sdk/pkg/leaderboardclient/leaderboard_data_v3"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/leaderboard"
)

// LeaderboardEntry contains a single entry from the leaderboard rankings.
type LeaderboardEntry struct {
	UserID string
	Rank   int64
	Point  float64
}

// UserRanking contains the user's rank and score on a leaderboard.
type UserRanking struct {
	Rank  int64
	Point float64
}

// LeaderboardClient wraps the AGS Leaderboard SDK for fetching user rankings.
type LeaderboardClient struct {
	service *leaderboard.LeaderboardDataV3Service
}

// NewLeaderboardClient creates a new leaderboard client.
func NewLeaderboardClient(
	tokenRepo repository.TokenRepository,
	configRepo repository.ConfigRepository,
) *LeaderboardClient {
	client := factory.NewLeaderboardClient(configRepo)

	service := &leaderboard.LeaderboardDataV3Service{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	return &LeaderboardClient{service: service}
}

// GetUserRanking fetches a user's ranking on a specific leaderboard.
// Returns nil if the user is not on the leaderboard (not an error).
func (c *LeaderboardClient) GetUserRanking(
	ctx context.Context,
	namespace string,
	leaderboardCode string,
	userID string,
) (*UserRanking, error) {
	params := leaderboard_data_v3.NewGetUserRankingAdminV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.LeaderboardCode = leaderboardCode
	params.UserID = userID

	resp, err := c.service.GetUserRankingAdminV3Short(params)
	if err != nil {
		// Check if this is a "user not found on leaderboard" error
		if isNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}

	if resp == nil || resp.AllTime == nil {
		return nil, nil
	}

	ranking := &UserRanking{}
	if resp.AllTime.Rank != nil {
		ranking.Rank = *resp.AllTime.Rank
	}
	if resp.AllTime.Point != nil {
		ranking.Point = *resp.AllTime.Point
	}

	return ranking, nil
}

// isNotFoundError checks if the error is a not-found error type.
func isNotFoundError(err error) bool {
	_, ok := err.(*leaderboard_data_v3.GetUserRankingAdminV3NotFound)
	return ok
}

// GetCycleRankings fetches the top N rankings from a leaderboard cycle.
func (c *LeaderboardClient) GetCycleRankings(
	ctx context.Context,
	namespace string,
	leaderboardCode string,
	cycleID string,
	limit int64,
) ([]LeaderboardEntry, error) {
	params := leaderboard_data_v3.NewGetCurrentCycleLeaderboardRankingAdminV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.LeaderboardCode = leaderboardCode
	params.CycleID = cycleID
	params.Limit = &limit

	resp, err := c.service.GetCurrentCycleLeaderboardRankingAdminV3Short(params)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Data == nil {
		return []LeaderboardEntry{}, nil
	}

	entries := make([]LeaderboardEntry, 0, len(resp.Data))
	for i, userPoint := range resp.Data {
		if userPoint == nil {
			continue
		}
		entry := LeaderboardEntry{
			Rank: int64(i + 1),
		}
		if userPoint.Point != nil {
			entry.Point = *userPoint.Point
		}
		if userPoint.UserID != nil && *userPoint.UserID != "" {
			entry.UserID = *userPoint.UserID
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// GetAllTimeRankings fetches the top N rankings from a leaderboard.
func (c *LeaderboardClient) GetAllTimeRankings(
	ctx context.Context,
	namespace string,
	leaderboardCode string,
	limit int64,
) ([]LeaderboardEntry, error) {
	params := leaderboard_data_v3.NewGetAllTimeLeaderboardRankingAdminV3Params()
	params.Context = ctx
	params.Namespace = namespace
	params.LeaderboardCode = leaderboardCode
	params.Limit = &limit

	resp, err := c.service.GetAllTimeLeaderboardRankingAdminV3Short(params)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Data == nil {
		return []LeaderboardEntry{}, nil
	}

	entries := make([]LeaderboardEntry, 0, len(resp.Data))
	for i, userPoint := range resp.Data {
		if userPoint == nil {
			continue
		}
		entry := LeaderboardEntry{
			Rank: int64(i + 1), // Rank is 1-indexed based on position in response
		}
		if userPoint.Point != nil {
			entry.Point = *userPoint.Point
		}
		if userPoint.UserID != nil && *userPoint.UserID != "" {
			entry.UserID = *userPoint.UserID
		}
		entries = append(entries, entry)
	}

	return entries, nil
}
