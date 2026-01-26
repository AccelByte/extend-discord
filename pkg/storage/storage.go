// Copyright (c) 2023 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package storage

import (
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/cloudsave"
)

type Storage interface {
	// Add your storage methods here
}

type CloudsaveStorage struct {
	csStorage *cloudsave.AdminGameRecordService
}

func NewCloudSaveStorage(csStorage *cloudsave.AdminGameRecordService) *CloudsaveStorage {
	return &CloudsaveStorage{
		csStorage: csStorage,
	}
}
