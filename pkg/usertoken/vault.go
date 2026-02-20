package usertoken

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_player_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

// PlayerRecordService is the subset of CloudSave admin player record APIs used by the vault.
type PlayerRecordService interface {
	AdminGetPlayerRecordHandlerV1Short(input *admin_player_record.AdminGetPlayerRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsPlayerRecordResponse, error)
	AdminPostPlayerRecordHandlerV1Short(input *admin_player_record.AdminPostPlayerRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsPlayerRecordResponse, error)
	AdminDeletePlayerRecordHandlerV1Short(input *admin_player_record.AdminDeletePlayerRecordHandlerV1Params) error
}

// CloudSaveVault stores encrypted AGS refresh tokens in CloudSave player records.
type CloudSaveVault struct {
	service   PlayerRecordService
	namespace string
	recordKey string
	cryptor   *TokenCryptor
	now       func() time.Time
}

func NewCloudSaveVault(service PlayerRecordService, namespace string, cryptor *TokenCryptor) (*CloudSaveVault, error) {
	if service == nil {
		return nil, fmt.Errorf("player record service is required")
	}
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if cryptor == nil {
		return nil, fmt.Errorf("token cryptor is required")
	}

	return &CloudSaveVault{
		service:   service,
		namespace: namespace,
		recordKey: RecordKey,
		cryptor:   cryptor,
		now:       time.Now,
	}, nil
}

func (v *CloudSaveVault) SaveRefreshToken(ctx context.Context, userID, refreshToken string, refreshExpiresIn int32) error {
	if userID == "" {
		return fmt.Errorf("user ID is required")
	}
	if refreshToken == "" {
		return fmt.Errorf("refresh token is required")
	}

	aad := buildAAD(v.namespace, userID, v.recordKey, v.cryptor.KeyVersion())
	ciphertext, nonce, err := v.cryptor.Encrypt(refreshToken, aad)
	if err != nil {
		return err
	}

	record := &EncryptedRefreshTokenRecord{
		Version:    recordVersion,
		Provider:   recordProvider,
		Ciphertext: ciphertext,
		Nonce:      nonce,
		UpdatedAt:  v.now().UTC().Format(time.RFC3339),
		KeyVersion: v.cryptor.KeyVersion(),
	}
	if refreshExpiresIn > 0 {
		record.RefreshExpiresAt = v.now().Unix() + int64(refreshExpiresIn)
	}

	params := admin_player_record.NewAdminPostPlayerRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = v.namespace
	params.UserID = userID
	params.Key = v.recordKey
	params.Body = record

	_, err = v.service.AdminPostPlayerRecordHandlerV1Short(params)
	if err != nil {
		return fmt.Errorf("save player token record: %w", err)
	}

	return nil
}

func (v *CloudSaveVault) LoadRefreshToken(ctx context.Context, userID string) (*StoredRefreshToken, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	params := admin_player_record.NewAdminGetPlayerRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = v.namespace
	params.UserID = userID
	params.Key = v.recordKey

	resp, err := v.service.AdminGetPlayerRecordHandlerV1Short(params)
	if err != nil {
		if isPlayerRecordNotFound(err) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, fmt.Errorf("load player token record: %w", err)
	}
	if resp == nil {
		return nil, ErrRefreshTokenNotFound
	}

	valueJSON, err := json.Marshal(resp.Value)
	if err != nil {
		return nil, fmt.Errorf("marshal record value: %w", err)
	}

	var record EncryptedRefreshTokenRecord
	if err = json.Unmarshal(valueJSON, &record); err != nil {
		return nil, fmt.Errorf("unmarshal record value: %w", err)
	}
	if record.Ciphertext == "" || record.Nonce == "" {
		return nil, fmt.Errorf("invalid encrypted refresh token record")
	}
	if record.KeyVersion <= 0 {
		record.KeyVersion = v.cryptor.KeyVersion()
	}

	aad := buildAAD(v.namespace, userID, v.recordKey, record.KeyVersion)
	refreshToken, err := v.cryptor.Decrypt(record.Ciphertext, record.Nonce, aad)
	if err != nil {
		return nil, err
	}

	stored := &StoredRefreshToken{RefreshToken: refreshToken}
	if record.RefreshExpiresAt > 0 {
		stored.RefreshExpiresAt = time.Unix(record.RefreshExpiresAt, 0).UTC()
	}

	return stored, nil
}

func (v *CloudSaveVault) DeleteRefreshToken(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	params := admin_player_record.NewAdminDeletePlayerRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = v.namespace
	params.UserID = userID
	params.Key = v.recordKey

	err := v.service.AdminDeletePlayerRecordHandlerV1Short(params)
	if err != nil && !isPlayerRecordNotFound(err) {
		return fmt.Errorf("delete player token record: %w", err)
	}
	return nil
}

func isPlayerRecordNotFound(err error) bool {
	var notFoundGet *admin_player_record.AdminGetPlayerRecordHandlerV1NotFound
	return errors.As(err, &notFoundGet)
}
