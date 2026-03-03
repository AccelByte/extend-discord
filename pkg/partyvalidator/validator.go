package partyvalidator

import (
	"context"
	"log/slog"
	"time"

	"extend-discord/pkg/config"
	"extend-discord/pkg/partycache"
)

// PartyCache is the subset of party cache operations needed by the validator.
type PartyCache interface {
	GetAllParties(ctx context.Context) ([]partycache.PartyEntry, error)
	ReplaceAllParties(ctx context.Context, parties []partycache.PartyEntry) error
}

// PartyChecker checks whether a party still exists in AGS.
type PartyChecker interface {
	CheckPartyExists(ctx context.Context, partyID string) (bool, error)
}

// ChannelDeleter deletes a Discord channel.
type ChannelDeleter interface {
	DeleteChannel(ctx context.Context, channelID string) error
}

// DefaultCleanupInterval is the default interval between party validation runs.
const DefaultCleanupInterval = 30 * time.Second

// Validator periodically checks cached parties against AGS and cleans up disbanded ones.
type Validator struct {
	cache        PartyCache
	checker      PartyChecker
	deleter      ChannelDeleter
	configGetter func() *config.PartyCloudSaveConfig
	logger       *slog.Logger
}

func NewValidator(
	cache PartyCache,
	checker PartyChecker,
	deleter ChannelDeleter,
	configGetter func() *config.PartyCloudSaveConfig,
	logger *slog.Logger,
) *Validator {
	return &Validator{
		cache:        cache,
		checker:      checker,
		deleter:      deleter,
		configGetter: configGetter,
		logger:       logger,
	}
}

// Start begins the validation loop as a background goroutine.
func (v *Validator) Start(ctx context.Context) {
	go func() {
		currentInterval := v.cleanupInterval()
		ticker := time.NewTicker(currentInterval)
		defer ticker.Stop()

		v.logger.Info("party validator started", "interval", currentInterval)

		for {
			select {
			case <-ctx.Done():
				v.logger.Info("party validator stopped")
				return
			case <-ticker.C:
				v.ValidateOnce(ctx)

				// Check if interval changed and reset ticker if needed.
				newInterval := v.cleanupInterval()
				if newInterval != currentInterval {
					v.logger.Info("party validator interval changed", "old", currentInterval, "new", newInterval)
					ticker.Reset(newInterval)
					currentInterval = newInterval
				}
			}
		}
	}()
}

// cleanupInterval returns the configured cleanup interval, defaulting to DefaultCleanupInterval.
func (v *Validator) cleanupInterval() time.Duration {
	cfg := v.configGetter()
	if cfg == nil || cfg.CleanupIntervalSeconds <= 0 {
		return DefaultCleanupInterval
	}
	return time.Duration(cfg.CleanupIntervalSeconds) * time.Second
}

// ValidateOnce runs a single validation pass. Exported for testing.
func (v *Validator) ValidateOnce(ctx context.Context) {
	cfg := v.configGetter()
	if cfg == nil || !cfg.Enabled {
		return
	}

	parties, err := v.cache.GetAllParties(ctx)
	if err != nil {
		v.logger.Error("party validator: failed to get cached parties", "error", err)
		return
	}
	if len(parties) == 0 {
		return
	}

	var valid []partycache.PartyEntry
	var invalid []partycache.PartyEntry

	for _, p := range parties {
		exists, err := v.checker.CheckPartyExists(ctx, p.PartyID)
		if err != nil {
			v.logger.Warn("party validator: failed to check party, keeping in cache",
				"party_id", p.PartyID, "error", err)
			valid = append(valid, p)
			continue
		}
		if exists {
			valid = append(valid, p)
		} else {
			invalid = append(invalid, p)
		}
	}

	if len(invalid) == 0 {
		return
	}

	// Clean up voice channels for invalid parties
	for _, p := range invalid {
		if p.VoiceChannelID == "" {
			continue
		}
		if err := v.deleter.DeleteChannel(ctx, p.VoiceChannelID); err != nil {
			v.logger.Warn("party validator: failed to delete voice channel",
				"party_id", p.PartyID, "voice_channel_id", p.VoiceChannelID, "error", err)
		}
	}

	// Replace cache with only valid parties
	if err := v.cache.ReplaceAllParties(ctx, valid); err != nil {
		v.logger.Error("party validator: failed to update cache", "error", err)
	} else {
		v.logger.Info("party validator: cleaned up disbanded parties",
			"removed", len(invalid), "remaining", len(valid))
	}
}
