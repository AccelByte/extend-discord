package partycache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclient/admin_game_record"
	"github.com/AccelByte/accelbyte-go-sdk/cloudsave-sdk/pkg/cloudsaveclientmodels"
)

const (
	recordKeyPrefix = "extend-discord-party-v1-"
	recordVersion   = 1
)

// GameRecordService is the subset of CloudSave admin game record APIs used by party cache.
type GameRecordService interface {
	AdminGetGameRecordHandlerV1Short(input *admin_game_record.AdminGetGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
	AdminPostGameRecordHandlerV1Short(input *admin_game_record.AdminPostGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
}

// CloudSavePartyCache stores party metadata in per-party CloudSave game records.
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
	UpdatedAt       string `json:"updated_at"`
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

func recordKeyForParty(partyID string) string {
	return recordKeyPrefix + partyID
}

func (c *CloudSavePartyCache) SetPartyMetadata(
	ctx context.Context,
	partyID, guildID, voiceChannelID, leaderDiscordID string,
) error {
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}

	record := &partyMetadataRecord{
		Version:         recordVersion,
		PartyID:         partyID,
		GuildID:         guildID,
		VoiceChannelID:  voiceChannelID,
		LeaderDiscordID: leaderDiscordID,
		UpdatedAt:       c.now().UTC().Format(time.RFC3339),
	}

	params := admin_game_record.NewAdminPostGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = recordKeyForParty(partyID)
	params.Body = record

	if _, err := c.service.AdminPostGameRecordHandlerV1Short(params); err != nil {
		return fmt.Errorf("save party cache record: %w", err)
	}
	return nil
}

func (c *CloudSavePartyCache) GetPartyVoiceChannelID(ctx context.Context, partyID string) (string, error) {
	if partyID == "" {
		return "", fmt.Errorf("party ID is required")
	}

	params := admin_game_record.NewAdminGetGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = recordKeyForParty(partyID)

	resp, err := c.service.AdminGetGameRecordHandlerV1Short(params)
	if err != nil {
		var notFound *admin_game_record.AdminGetGameRecordHandlerV1NotFound
		if errors.As(err, &notFound) {
			return "", nil
		}
		return "", fmt.Errorf("load party cache record: %w", err)
	}
	if resp == nil || resp.Value == nil {
		return "", nil
	}

	valueJSON, err := json.Marshal(resp.Value)
	if err != nil {
		return "", fmt.Errorf("marshal party cache record: %w", err)
	}

	var record partyMetadataRecord
	if err = json.Unmarshal(valueJSON, &record); err != nil {
		return "", fmt.Errorf("unmarshal party cache record: %w", err)
	}
	return strings.TrimSpace(record.VoiceChannelID), nil
}
