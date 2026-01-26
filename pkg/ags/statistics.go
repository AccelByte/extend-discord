// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package ags

import (
	"context"

	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/social"
	"github.com/AccelByte/accelbyte-go-sdk/social-sdk/pkg/socialclient/user_statistic"
)

// StatisticsClient wraps the AGS Social SDK for fetching user statistics.
type StatisticsClient struct {
	service *social.UserStatisticService
}

// NewStatisticsClient creates a new statistics client.
func NewStatisticsClient(
	tokenRepo repository.TokenRepository,
	configRepo repository.ConfigRepository,
) *StatisticsClient {
	client := factory.NewSocialClient(configRepo)

	service := &social.UserStatisticService{
		Client:           client,
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	return &StatisticsClient{service: service}
}

// GetUserStatItems fetches the specified stat items for a user.
// Returns a map of stat code -> value. Missing stats are not included in the map.
func (c *StatisticsClient) GetUserStatItems(
	ctx context.Context,
	namespace string,
	userID string,
	statCodes []string,
) (map[string]float64, error) {
	if len(statCodes) == 0 {
		return make(map[string]float64), nil
	}

	params := user_statistic.NewAdminListUsersStatItemsParams()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID
	params.StatCodes = statCodes

	resp, err := c.service.AdminListUsersStatItemsShort(params)
	if err != nil {
		return nil, err
	}

	result := make(map[string]float64)
	if resp == nil {
		return result, nil
	}

	for _, item := range resp {
		if item == nil || item.StatCode == "" {
			continue
		}
		result[item.StatCode] = item.Value
	}

	return result, nil
}
