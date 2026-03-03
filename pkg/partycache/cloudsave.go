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
	recordKey     = "extend-discord-party-cache-v2"
	recordVersion = 2
)

// GameRecordService is the subset of CloudSave admin game record APIs used by party cache.
type GameRecordService interface {
	AdminGetGameRecordHandlerV1Short(input *admin_game_record.AdminGetGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
	AdminPostGameRecordHandlerV1Short(input *admin_game_record.AdminPostGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
	AdminPutGameRecordHandlerV1Short(input *admin_game_record.AdminPutGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
}

// PartyEntry is a single party's metadata stored in the centralized cache.
type PartyEntry struct {
	PartyID         string `json:"party_id"`
	VoiceChannelID  string `json:"voice_channel_id,omitempty"`
	LeaderDiscordID string `json:"leader_discord_id,omitempty"`
	UpdatedAt       string `json:"updated_at"`
}

// CloudSavePartyCache stores all active party metadata in a single CloudSave game record.
// POST appends to the parties array; PUT replaces the entire record for cleanup.
type CloudSavePartyCache struct {
	service   GameRecordService
	namespace string
	now       func() time.Time
}

type partyCacheRecord struct {
	Version int          `json:"version"`
	Parties []PartyEntry `json:"parties"`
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

// SetPartyMetadata appends a party entry to the centralized cache via POST (array append).
func (c *CloudSavePartyCache) SetPartyMetadata(
	ctx context.Context,
	partyID, voiceChannelID, leaderDiscordID string,
) error {
	if partyID == "" {
		return fmt.Errorf("party ID is required")
	}

	record := &partyCacheRecord{
		Version: recordVersion,
		Parties: []PartyEntry{{
			PartyID:         partyID,
			VoiceChannelID:  voiceChannelID,
			LeaderDiscordID: leaderDiscordID,
			UpdatedAt:       c.now().UTC().Format(time.RFC3339),
		}},
	}

	params := admin_game_record.NewAdminPostGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = recordKey
	params.Body = record

	if _, err := c.service.AdminPostGameRecordHandlerV1Short(params); err != nil {
		return fmt.Errorf("append party to cache: %w", err)
	}
	return nil
}

// GetPartyVoiceChannelID retrieves the voice channel ID for a party by scanning the cache array.
func (c *CloudSavePartyCache) GetPartyVoiceChannelID(ctx context.Context, partyID string) (string, error) {
	if partyID == "" {
		return "", fmt.Errorf("party ID is required")
	}

	parties, err := c.GetAllParties(ctx)
	if err != nil {
		return "", err
	}

	// Return the last matching entry (most recent append)
	for i := len(parties) - 1; i >= 0; i-- {
		if parties[i].PartyID == partyID {
			return strings.TrimSpace(parties[i].VoiceChannelID), nil
		}
	}
	return "", nil
}

// GetAllParties returns all party entries from the centralized cache.
func (c *CloudSavePartyCache) GetAllParties(ctx context.Context) ([]PartyEntry, error) {
	params := admin_game_record.NewAdminGetGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = recordKey

	resp, err := c.service.AdminGetGameRecordHandlerV1Short(params)
	if err != nil {
		var notFound *admin_game_record.AdminGetGameRecordHandlerV1NotFound
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("load party cache: %w", err)
	}
	if resp == nil || resp.Value == nil {
		return nil, nil
	}

	valueJSON, err := json.Marshal(resp.Value)
	if err != nil {
		return nil, fmt.Errorf("marshal party cache: %w", err)
	}

	var record partyCacheRecord
	if err = json.Unmarshal(valueJSON, &record); err != nil {
		return nil, fmt.Errorf("unmarshal party cache: %w", err)
	}
	return record.Parties, nil
}

// ReplaceAllParties overwrites the entire cache with the given entries via PUT.
func (c *CloudSavePartyCache) ReplaceAllParties(ctx context.Context, parties []PartyEntry) error {
	record := &partyCacheRecord{
		Version: recordVersion,
		Parties: parties,
	}

	params := admin_game_record.NewAdminPutGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = c.namespace
	params.Key = recordKey
	params.Body = record

	if _, err := c.service.AdminPutGameRecordHandlerV1Short(params); err != nil {
		return fmt.Errorf("replace party cache: %w", err)
	}
	return nil
}
