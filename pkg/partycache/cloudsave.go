package partycache

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

const (
	RecordKey     = "extend-discord-party-cache-v1"
	recordVersion = 1
	maxSetRetries = 5
)

// GameRecordService is the subset of CloudSave admin game record APIs used by party cache.
type GameRecordService interface {
	AdminGetGameRecordHandlerV1Short(input *admin_game_record.AdminGetGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
	AdminPostGameRecordHandlerV1Short(input *admin_game_record.AdminPostGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
}

// CloudSavePartyCache stores party metadata in CloudSave game records.
type CloudSavePartyCache struct {
	service   GameRecordService
	namespace string
	now       func() time.Time
}

type partyMetadataRecord struct {
	Version         int    `json:"version"`
	PartyID         string `json:"party_id"`
	GuildID         string `json:"guild_id,omitempty"`
	VoiceChannelID  string `json:"voice_channel_id,omitempty"`
	LeaderDiscordID string `json:"leader_discord_id,omitempty"`
	WriteToken      string `json:"write_token,omitempty"`
	UpdatedAt       string `json:"updated_at"`
}

type partyCacheRecord struct {
	Version   int                             `json:"version"`
	Revision  int64                           `json:"revision"`
	Parties   map[string]*partyMetadataRecord `json:"parties"`
	UpdatedAt string                          `json:"updated_at"`
}

func NewCloudSavePartyCache(service GameRecordService, namespace string) (*CloudSavePartyCache, error) {
	if service == nil {
		return nil, fmt.Errorf("game record service is required")
	}
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}

	return &CloudSavePartyCache{
		service:   service,
		namespace: namespace,
		now:       time.Now,
	}, nil
}

func (c *CloudSavePartyCache) SetPartyMetadata(
	ctx context.Context,
	partyID, guildID, voiceChannelID, leaderDiscordID string,
) error {
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}

	writeToken, err := generateWriteToken()
	if err != nil {
		return fmt.Errorf("generate write token: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= maxSetRetries; attempt++ {
		cacheRecord, loadErr := c.loadCacheRecord(ctx)
		if loadErr != nil {
			lastErr = loadErr
			if !sleepRetry(ctx, attempt) {
				break
			}
			continue
		}
		if cacheRecord.Parties == nil {
			cacheRecord.Parties = make(map[string]*partyMetadataRecord)
		}

		nextRevision := cacheRecord.Revision + 1
		cacheRecord.Parties[partyID] = &partyMetadataRecord{
			Version:         recordVersion,
			PartyID:         partyID,
			GuildID:         guildID,
			VoiceChannelID:  voiceChannelID,
			LeaderDiscordID: leaderDiscordID,
			WriteToken:      writeToken,
			UpdatedAt:       c.now().UTC().Format(time.RFC3339),
		}
		cacheRecord.Version = recordVersion
		cacheRecord.Revision = nextRevision
		cacheRecord.UpdatedAt = c.now().UTC().Format(time.RFC3339)

		if saveErr := c.saveCacheRecord(ctx, cacheRecord); saveErr != nil {
			lastErr = saveErr
			if !sleepRetry(ctx, attempt) {
				break
			}
			continue
		}

		matched, verifyErr := c.verifyWrite(ctx, partyID, writeToken, nextRevision)
		if verifyErr == nil && matched {
			return nil
		}
		if verifyErr != nil {
			lastErr = verifyErr
		} else {
			lastErr = fmt.Errorf("version guard mismatch")
		}
		if !sleepRetry(ctx, attempt) {
			break
		}
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("unknown write failure")
	}
	return fmt.Errorf("save party cache record: %w", lastErr)
}

func (c *CloudSavePartyCache) GetPartyVoiceChannelID(ctx context.Context, partyID string) (string, error) {
	if partyID == "" {
		return "", fmt.Errorf("party ID is required")
	}

	cacheRecord, err := c.loadCacheRecord(ctx)
	if err != nil {
		return "", err
	}
	if cacheRecord.Parties == nil {
		return "", nil
	}
	record, ok := cacheRecord.Parties[partyID]
	if !ok || record == nil {
		return "", nil
	}
	return strings.TrimSpace(record.VoiceChannelID), nil
}

func (c *CloudSavePartyCache) saveCacheRecord(ctx context.Context, record *partyCacheRecord) error {
	params := admin_game_record.NewAdminPostGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = RecordKey
	params.Body = record

	if _, err := c.service.AdminPostGameRecordHandlerV1Short(params); err != nil {
		return fmt.Errorf("save party cache record: %w", err)
	}
	return nil
}

func (c *CloudSavePartyCache) loadCacheRecord(ctx context.Context) (*partyCacheRecord, error) {
	params := admin_game_record.NewAdminGetGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = RecordKey

	resp, err := c.service.AdminGetGameRecordHandlerV1Short(params)
	if err != nil {
		var notFound *admin_game_record.AdminGetGameRecordHandlerV1NotFound
		if errors.As(err, &notFound) {
			return &partyCacheRecord{Version: recordVersion, Revision: 0, Parties: map[string]*partyMetadataRecord{}}, nil
		}
		return nil, fmt.Errorf("load party cache record: %w", err)
	}
	if resp == nil || resp.Value == nil {
		return &partyCacheRecord{Version: recordVersion, Revision: 0, Parties: map[string]*partyMetadataRecord{}}, nil
	}

	valueJSON, err := json.Marshal(resp.Value)
	if err != nil {
		return nil, fmt.Errorf("marshal party cache record: %w", err)
	}

	var record partyCacheRecord
	if err = json.Unmarshal(valueJSON, &record); err != nil {
		return nil, fmt.Errorf("unmarshal party cache record: %w", err)
	}
	if record.Parties == nil {
		record.Parties = map[string]*partyMetadataRecord{}
	}

	return &record, nil
}

func (c *CloudSavePartyCache) verifyWrite(
	ctx context.Context,
	partyID, writeToken string,
	expectedMinRevision int64,
) (bool, error) {
	record, err := c.loadCacheRecord(ctx)
	if err != nil {
		return false, err
	}
	entry, ok := record.Parties[partyID]
	if !ok || entry == nil {
		return false, nil
	}
	if record.Revision < expectedMinRevision {
		return false, nil
	}
	return entry.WriteToken == writeToken, nil
}

func sleepRetry(ctx context.Context, attempt int) bool {
	if attempt >= maxSetRetries {
		return false
	}

	backoff := time.Duration(attempt*20) * time.Millisecond
	timer := time.NewTimer(backoff)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func generateWriteToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b[:]), nil
}
