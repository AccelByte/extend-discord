package clan

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type WhitelistCache struct {
	mu      sync.RWMutex
	store   *CloudSaveStore
	entries map[string]SyncedClan
}

func NewWhitelistCache(store *CloudSaveStore) *WhitelistCache {
	return &WhitelistCache{
		store:   store,
		entries: map[string]SyncedClan{},
	}
}

func (c *WhitelistCache) Load(ctx context.Context) error {
	whitelist, err := c.store.LoadWhitelist(ctx)
	if err != nil {
		return err
	}

	next := make(map[string]SyncedClan, len(whitelist.SyncedClans))
	for _, entry := range whitelist.SyncedClans {
		groupID := strings.TrimSpace(entry.ABGroupID)
		if groupID == "" {
			continue
		}
		next[groupID] = entry
	}

	c.mu.Lock()
	c.entries = next
	c.mu.Unlock()
	return nil
}

func (c *WhitelistCache) StartRefreshLoop(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := c.Load(ctx); err != nil && logger != nil {
					logger.Warn("failed to refresh clan whitelist cache", "error", err)
				}
			}
		}
	}()
}

func (c *WhitelistCache) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

func (c *WhitelistCache) Get(groupID string) (SyncedClan, bool) {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return SyncedClan{}, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[groupID]
	return entry, ok
}

func (c *WhitelistCache) Upsert(entry SyncedClan) {
	groupID := strings.TrimSpace(entry.ABGroupID)
	if groupID == "" {
		return
	}

	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[string]SyncedClan{}
	}
	c.entries[groupID] = entry
	c.mu.Unlock()
}

func (c *WhitelistCache) Remove(groupID string) {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return
	}

	c.mu.Lock()
	delete(c.entries, groupID)
	c.mu.Unlock()
}

func (c *WhitelistCache) Snapshot() []SyncedClan {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]SyncedClan, 0, len(c.entries))
	for _, entry := range c.entries {
		out = append(out, entry)
	}
	return out
}
