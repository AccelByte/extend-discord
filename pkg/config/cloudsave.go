// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package config

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/cloudsave"
)

var ErrConfigNotFound = errors.New("config not found in CloudSave")

type CloudSaveClient struct {
	service   *cloudsave.AdminGameRecordService
	namespace string
}

func NewCloudSaveClient(service *cloudsave.AdminGameRecordService, namespace string) *CloudSaveClient {
	return &CloudSaveClient{
		service:   service,
		namespace: namespace,
	}
}

func (c *CloudSaveClient) GetConfig(ctx context.Context) (*CloudSaveConfig, error) {
	input := &admin_game_record.AdminGetGameRecordHandlerV1Params{
		Key:       GameRecordKey,
		Namespace: c.namespace,
		Context:   ctx,
	}

	response, err := c.service.AdminGetGameRecordHandlerV1Short(input)
	if err != nil {
		errStr := err.Error()
		if contains404(errStr) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}

	valueJSON, err := json.Marshal(response.Value)
	if err != nil {
		return nil, err
	}

	var config CloudSaveConfig
	if err := json.Unmarshal(valueJSON, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *CloudSaveClient) SaveConfig(ctx context.Context, config *CloudSaveConfig) error {
	input := &admin_game_record.AdminPostGameRecordHandlerV1Params{
		Body:      config,
		Key:       GameRecordKey,
		Namespace: c.namespace,
		Context:   ctx,
	}

	_, err := c.service.AdminPostGameRecordHandlerV1Short(input)
	return err
}

func (c *CloudSaveClient) GetClanSyncConfig(ctx context.Context) (*ClanSyncCloudSaveConfig, error) {
	input := &admin_game_record.AdminGetGameRecordHandlerV1Params{
		Key:       ClanSyncRecordKey,
		Namespace: c.namespace,
		Context:   ctx,
	}

	response, err := c.service.AdminGetGameRecordHandlerV1Short(input)
	if err != nil {
		errStr := err.Error()
		if contains404(errStr) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}

	valueJSON, err := json.Marshal(response.Value)
	if err != nil {
		return nil, err
	}

	var config ClanSyncCloudSaveConfig
	if err := json.Unmarshal(valueJSON, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *CloudSaveClient) SaveClanSyncConfig(ctx context.Context, config *ClanSyncCloudSaveConfig) error {
	config.Meta = &RecordMeta{SetBy: SetByServer}

	// Use PUT (full replace) instead of POST (JSON merge) to avoid
	// duplicate entries in the requests array from merge semantics.
	input := &admin_game_record.AdminPutGameRecordHandlerV1Params{
		Body:      config,
		Key:       ClanSyncRecordKey,
		Namespace: c.namespace,
		Context:   ctx,
	}

	_, err := c.service.AdminPutGameRecordHandlerV1Short(input)
	return err
}

func contains404(errStr string) bool {
	return len(errStr) >= 3 && (errStr[:3] == "404" ||
		(len(errStr) > 10 && (errStr[0:10] == "404 (body:" || containsSubstring(errStr, "404") || containsSubstring(errStr, "not found"))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
