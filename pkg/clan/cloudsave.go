package clan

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
	SyncRequestsRecordKey = "discord_clan_sync_requests"
	WhitelistRecordKey    = "discord_clan_sync_whitelist"

	recordVersion            = 1
	maxWhitelistWriteRetries = 2
)

type SyncRequestStatus string

const (
	SyncRequestStatusPending  SyncRequestStatus = "pending"
	SyncRequestStatusApproved SyncRequestStatus = "approved"
	SyncRequestStatusRejected SyncRequestStatus = "rejected"
)

type SyncRequest struct {
	ABGroupID                string            `json:"ab_group_id"`
	RequestedByABUserID      string            `json:"requested_by_ab_user_id"`
	RequestedByDiscordUserID string            `json:"requested_by_discord_user_id"`
	Status                   SyncRequestStatus `json:"status"`
	RejectReason             string            `json:"reject_reason,omitempty"`
	CreatedAt                string            `json:"created_at"`
	UpdatedAt                string            `json:"updated_at"`
}

type SyncedClan struct {
	ABGroupID       string `json:"ab_group_id"`
	DiscordRoleID   string `json:"discord_role_id"`
	GroupNameCached string `json:"group_name_cached"`
	ApprovedAt      string `json:"approved_at"`
}

type Whitelist struct {
	SyncedClans []SyncedClan `json:"synced_clans"`
	UpdatedAt   string       `json:"updated_at"`
}

type requestsRecord struct {
	Version   int                     `json:"version"`
	Requests  map[string]*SyncRequest `json:"requests"`
	UpdatedAt string                  `json:"updated_at"`
}

type whitelistRecord struct {
	Version     int          `json:"version,omitempty"`
	Revision    int64        `json:"revision,omitempty"`
	SyncedClans []SyncedClan `json:"synced_clans"`
	UpdatedAt   string       `json:"updated_at"`
}

// GameRecordService is the subset of CloudSave admin game record APIs used by clan sync storage.
type GameRecordService interface {
	AdminGetGameRecordHandlerV1Short(input *admin_game_record.AdminGetGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
	AdminPostGameRecordHandlerV1Short(input *admin_game_record.AdminPostGameRecordHandlerV1Params) (*cloudsaveclientmodels.ModelsGameRecordAdminResponse, error)
}

type CloudSaveStore struct {
	service   GameRecordService
	namespace string
	now       func() time.Time
}

func NewCloudSaveStore(service GameRecordService, namespace string) (*CloudSaveStore, error) {
	if service == nil {
		return nil, fmt.Errorf("game record service is required")
	}
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	return &CloudSaveStore{
		service:   service,
		namespace: namespace,
		now:       time.Now,
	}, nil
}

func (s *CloudSaveStore) GetSyncRequest(ctx context.Context, groupID string) (*SyncRequest, error) {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return nil, fmt.Errorf("group ID is required")
	}

	record, err := s.loadRequestsRecord(ctx)
	if err != nil {
		return nil, err
	}
	if record.Requests == nil {
		return nil, nil
	}
	req, ok := record.Requests[groupID]
	if !ok || req == nil {
		return nil, nil
	}
	cloned := *req
	return &cloned, nil
}

func (s *CloudSaveStore) UpsertSyncRequest(ctx context.Context, req *SyncRequest) error {
	if req == nil {
		return fmt.Errorf("sync request is required")
	}
	req.ABGroupID = strings.TrimSpace(req.ABGroupID)
	if req.ABGroupID == "" {
		return fmt.Errorf("group ID is required")
	}

	record, err := s.loadRequestsRecord(ctx)
	if err != nil {
		return err
	}
	if record.Requests == nil {
		record.Requests = map[string]*SyncRequest{}
	}

	now := s.now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(req.CreatedAt) == "" {
		req.CreatedAt = now
	}
	req.UpdatedAt = now
	record.Version = recordVersion
	record.UpdatedAt = now

	cloned := *req
	record.Requests[req.ABGroupID] = &cloned
	return s.saveRecord(ctx, SyncRequestsRecordKey, record)
}

func (s *CloudSaveStore) LoadWhitelist(ctx context.Context) (*Whitelist, error) {
	record, err := s.loadWhitelistRecord(ctx)
	if err != nil {
		return nil, err
	}
	return cloneWhitelist(&Whitelist{
		SyncedClans: record.SyncedClans,
		UpdatedAt:   record.UpdatedAt,
	}), nil
}

func (s *CloudSaveStore) AddWhitelistEntry(ctx context.Context, entry SyncedClan) error {
	entry.ABGroupID = strings.TrimSpace(entry.ABGroupID)
	entry.DiscordRoleID = strings.TrimSpace(entry.DiscordRoleID)
	if entry.ABGroupID == "" {
		return fmt.Errorf("group ID is required")
	}
	if entry.DiscordRoleID == "" {
		return fmt.Errorf("discord role ID is required")
	}
	if strings.TrimSpace(entry.ApprovedAt) == "" {
		entry.ApprovedAt = s.now().UTC().Format(time.RFC3339)
	}

	var lastErr error
	for attempt := 1; attempt <= maxWhitelistWriteRetries; attempt++ {
		record, err := s.loadWhitelistRecord(ctx)
		if err != nil {
			lastErr = err
			continue
		}

		upserted := false
		for i, synced := range record.SyncedClans {
			if synced.ABGroupID == entry.ABGroupID {
				record.SyncedClans[i] = entry
				upserted = true
				break
			}
		}
		if !upserted {
			record.SyncedClans = append(record.SyncedClans, entry)
		}
		record.Revision++
		record.Version = recordVersion
		record.UpdatedAt = s.now().UTC().Format(time.RFC3339)

		if err = s.saveRecord(ctx, WhitelistRecordKey, record); err != nil {
			lastErr = err
			continue
		}

		ok, verifyErr := s.verifyWhitelistEntry(ctx, entry.ABGroupID, entry.DiscordRoleID)
		if verifyErr != nil {
			lastErr = verifyErr
			continue
		}
		if ok {
			return nil
		}
		lastErr = fmt.Errorf("version guard mismatch")
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("unknown write failure")
	}
	return fmt.Errorf("save whitelist record: %w", lastErr)
}

func (s *CloudSaveStore) RemoveWhitelistEntry(ctx context.Context, groupID string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("group ID is required")
	}

	var lastErr error
	for attempt := 1; attempt <= maxWhitelistWriteRetries; attempt++ {
		record, err := s.loadWhitelistRecord(ctx)
		if err != nil {
			lastErr = err
			continue
		}

		filtered := make([]SyncedClan, 0, len(record.SyncedClans))
		for _, synced := range record.SyncedClans {
			if synced.ABGroupID == groupID {
				continue
			}
			filtered = append(filtered, synced)
		}
		record.SyncedClans = filtered
		record.Revision++
		record.Version = recordVersion
		record.UpdatedAt = s.now().UTC().Format(time.RFC3339)

		if err = s.saveRecord(ctx, WhitelistRecordKey, record); err != nil {
			lastErr = err
			continue
		}

		ok, verifyErr := s.verifyWhitelistRemoved(ctx, groupID)
		if verifyErr != nil {
			lastErr = verifyErr
			continue
		}
		if ok {
			return nil
		}
		lastErr = fmt.Errorf("version guard mismatch")
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("unknown write failure")
	}
	return fmt.Errorf("save whitelist record: %w", lastErr)
}

func (s *CloudSaveStore) verifyWhitelistEntry(ctx context.Context, groupID, roleID string) (bool, error) {
	whitelist, err := s.LoadWhitelist(ctx)
	if err != nil {
		return false, err
	}
	for _, synced := range whitelist.SyncedClans {
		if synced.ABGroupID == groupID {
			return synced.DiscordRoleID == roleID, nil
		}
	}
	return false, nil
}

func (s *CloudSaveStore) verifyWhitelistRemoved(ctx context.Context, groupID string) (bool, error) {
	whitelist, err := s.LoadWhitelist(ctx)
	if err != nil {
		return false, err
	}
	for _, synced := range whitelist.SyncedClans {
		if synced.ABGroupID == groupID {
			return false, nil
		}
	}
	return true, nil
}

func (s *CloudSaveStore) loadRequestsRecord(ctx context.Context) (*requestsRecord, error) {
	var record requestsRecord
	if err := s.loadRecord(ctx, SyncRequestsRecordKey, &record); err != nil {
		return nil, err
	}
	if record.Requests == nil {
		record.Requests = map[string]*SyncRequest{}
	}
	if record.Version == 0 {
		record.Version = recordVersion
	}
	return &record, nil
}

func (s *CloudSaveStore) loadWhitelistRecord(ctx context.Context) (*whitelistRecord, error) {
	var record whitelistRecord
	if err := s.loadRecord(ctx, WhitelistRecordKey, &record); err != nil {
		return nil, err
	}
	if record.Version == 0 {
		record.Version = recordVersion
	}
	if record.SyncedClans == nil {
		record.SyncedClans = []SyncedClan{}
	}
	return &record, nil
}

func (s *CloudSaveStore) loadRecord(ctx context.Context, key string, out interface{}) error {
	params := admin_game_record.NewAdminGetGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = s.namespace
	params.Key = key

	resp, err := s.service.AdminGetGameRecordHandlerV1Short(params)
	if err != nil {
		var notFound *admin_game_record.AdminGetGameRecordHandlerV1NotFound
		if errors.As(err, &notFound) {
			return nil
		}
		return fmt.Errorf("load record %s: %w", key, err)
	}
	if resp == nil || resp.Value == nil {
		return nil
	}

	payload, err := json.Marshal(resp.Value)
	if err != nil {
		return fmt.Errorf("marshal record %s: %w", key, err)
	}
	if err = json.Unmarshal(payload, out); err != nil {
		return fmt.Errorf("unmarshal record %s: %w", key, err)
	}
	return nil
}

func (s *CloudSaveStore) saveRecord(ctx context.Context, key string, body interface{}) error {
	params := admin_game_record.NewAdminPostGameRecordHandlerV1Params()
	params.Context = ctx
	params.Namespace = s.namespace
	params.Key = key
	params.Body = body

	if _, err := s.service.AdminPostGameRecordHandlerV1Short(params); err != nil {
		return fmt.Errorf("save record %s: %w", key, err)
	}
	return nil
}

func cloneWhitelist(input *Whitelist) *Whitelist {
	if input == nil {
		return &Whitelist{SyncedClans: []SyncedClan{}}
	}

	out := &Whitelist{
		SyncedClans: make([]SyncedClan, len(input.SyncedClans)),
		UpdatedAt:   input.UpdatedAt,
	}
	copy(out.SyncedClans, input.SyncedClans)
	return out
}
