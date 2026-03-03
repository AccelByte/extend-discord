package partyvalidator

import (
	"context"
	"log/slog"
	"testing"

	"extend-discord/pkg/config"
	"extend-discord/pkg/partycache"
)

type fakePartyCache struct {
	parties    []partycache.PartyEntry
	replaced   []partycache.PartyEntry
	replacedOK bool
}

func (f *fakePartyCache) GetAllParties(ctx context.Context) ([]partycache.PartyEntry, error) {
	return f.parties, nil
}

func (f *fakePartyCache) ReplaceAllParties(ctx context.Context, parties []partycache.PartyEntry) error {
	f.replaced = parties
	f.replacedOK = true
	return nil
}

type fakePartyChecker struct {
	existing map[string]bool
}

func (f *fakePartyChecker) CheckPartyExists(ctx context.Context, partyID string) (bool, error) {
	return f.existing[partyID], nil
}

type fakeChannelDeleter struct {
	deleted []string
}

func (f *fakeChannelDeleter) DeleteChannel(ctx context.Context, channelID string) error {
	f.deleted = append(f.deleted, channelID)
	return nil
}

func enabledConfig() *config.PartyCloudSaveConfig {
	return &config.PartyCloudSaveConfig{
		Enabled:             true,
		SessionTemplateName: "test-template",
	}
}

func TestValidateOnce_RemovesInvalidParties(t *testing.T) {
	cache := &fakePartyCache{
		parties: []partycache.PartyEntry{
			{PartyID: "valid-1", VoiceChannelID: "vc-1"},
			{PartyID: "gone-1", VoiceChannelID: "vc-2"},
			{PartyID: "valid-2", VoiceChannelID: "vc-3"},
		},
	}
	checker := &fakePartyChecker{existing: map[string]bool{
		"valid-1": true,
		"valid-2": true,
	}}
	deleter := &fakeChannelDeleter{}

	v := NewValidator(cache, checker, deleter, enabledConfig, slog.Default())
	v.ValidateOnce(context.Background())

	if !cache.replacedOK {
		t.Fatal("expected ReplaceAllParties to be called")
	}
	if len(cache.replaced) != 2 {
		t.Fatalf("remaining parties = %d, want 2", len(cache.replaced))
	}
	if len(deleter.deleted) != 1 || deleter.deleted[0] != "vc-2" {
		t.Fatalf("deleted channels = %v, want [vc-2]", deleter.deleted)
	}
}

func TestValidateOnce_SkipsWhenDisabled(t *testing.T) {
	cache := &fakePartyCache{
		parties: []partycache.PartyEntry{{PartyID: "p1", VoiceChannelID: "vc-1"}},
	}
	checker := &fakePartyChecker{existing: map[string]bool{}}
	deleter := &fakeChannelDeleter{}

	disabledCfg := func() *config.PartyCloudSaveConfig {
		return &config.PartyCloudSaveConfig{Enabled: false}
	}

	v := NewValidator(cache, checker, deleter, disabledCfg, slog.Default())
	v.ValidateOnce(context.Background())

	if cache.replacedOK {
		t.Fatal("should not replace when disabled")
	}
	if len(deleter.deleted) != 0 {
		t.Fatal("should not delete channels when disabled")
	}
}

func TestValidateOnce_SkipsWhenCacheEmpty(t *testing.T) {
	cache := &fakePartyCache{parties: nil}
	checker := &fakePartyChecker{existing: map[string]bool{}}
	deleter := &fakeChannelDeleter{}

	v := NewValidator(cache, checker, deleter, enabledConfig, slog.Default())
	v.ValidateOnce(context.Background())

	if cache.replacedOK {
		t.Fatal("should not call ReplaceAllParties when cache is empty")
	}
}

func TestValidateOnce_NoChangeWhenAllValid(t *testing.T) {
	cache := &fakePartyCache{
		parties: []partycache.PartyEntry{
			{PartyID: "valid-1", VoiceChannelID: "vc-1"},
		},
	}
	checker := &fakePartyChecker{existing: map[string]bool{"valid-1": true}}
	deleter := &fakeChannelDeleter{}

	v := NewValidator(cache, checker, deleter, enabledConfig, slog.Default())
	v.ValidateOnce(context.Background())

	if cache.replacedOK {
		t.Fatal("should not call ReplaceAllParties when nothing changed")
	}
	if len(deleter.deleted) != 0 {
		t.Fatal("should not delete any channels when all valid")
	}
}

func TestValidateOnce_DeletesVoiceChannelForInvalid(t *testing.T) {
	cache := &fakePartyCache{
		parties: []partycache.PartyEntry{
			{PartyID: "gone-1", VoiceChannelID: "vc-1"},
			{PartyID: "gone-2", VoiceChannelID: ""},
		},
	}
	checker := &fakePartyChecker{existing: map[string]bool{}}
	deleter := &fakeChannelDeleter{}

	v := NewValidator(cache, checker, deleter, enabledConfig, slog.Default())
	v.ValidateOnce(context.Background())

	if len(deleter.deleted) != 1 || deleter.deleted[0] != "vc-1" {
		t.Fatalf("deleted channels = %v, want [vc-1]", deleter.deleted)
	}
}
