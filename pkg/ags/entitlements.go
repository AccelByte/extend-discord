// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package ags

import (
	"context"

	"github.com/AccelByte/accelbyte-go-sdk/platform-sdk/pkg/platformclient/entitlement"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/platform"
)

type EntitlementClient struct {
	service *platform.EntitlementService
}

func NewEntitlementClient(
	tokenRepo repository.TokenRepository,
	configRepo repository.ConfigRepository,
) *EntitlementClient {
	service := &platform.EntitlementService{
		Client:           factory.NewPlatformClient(configRepo),
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	return &EntitlementClient{service: service}
}

func (c *EntitlementClient) ListUserEntitlementSKUs(ctx context.Context, namespace, userID string) ([]string, error) {
	limit := int32(100)
	offset := int32(0)
	results := make([]string, 0)

	for {
		params := entitlement.NewQueryUserEntitlementsParams()
		params.Context = ctx
		params.Namespace = namespace
		params.UserID = userID
		params.Limit = &limit
		params.Offset = &offset

		resp, err := c.service.QueryUserEntitlementsShort(params)
		if err != nil {
			return nil, err
		}
		if resp == nil || len(resp.Data) == 0 {
			return results, nil
		}

		for _, item := range resp.Data {
			if item == nil || item.Sku == "" {
				continue
			}
			results = append(results, item.Sku)
		}

		if resp.Paging == nil || resp.Paging.Next == "" {
			return results, nil
		}

		offset += limit
	}
}
