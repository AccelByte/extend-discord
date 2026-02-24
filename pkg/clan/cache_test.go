package clan

import (
	"context"
	"testing"
)

func TestWhitelistCache_LoadAndLookup(t *testing.T) {
	svc := &fakeGameRecordService{}
	store, err := NewCloudSaveStore(svc, "test-ns")
	if err != nil {
		t.Fatalf("NewCloudSaveStore() error = %v", err)
	}
	if err = store.AddWhitelistEntry(context.Background(), SyncedClan{
		ABGroupID:     "group-1",
		DiscordRoleID: "role-1",
	}); err != nil {
		t.Fatalf("AddWhitelistEntry() error = %v", err)
	}

	cache := NewWhitelistCache(store)
	if err = cache.Load(context.Background()); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cache.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", cache.Count())
	}
	entry, ok := cache.Get("group-1")
	if !ok {
		t.Fatal("Get(group-1) = not found, want found")
	}
	if entry.DiscordRoleID != "role-1" {
		t.Fatalf("role ID = %q, want role-1", entry.DiscordRoleID)
	}
}

func TestWhitelistCache_UpsertAndRemove(t *testing.T) {
	cache := NewWhitelistCache(nil)

	cache.Upsert(SyncedClan{ABGroupID: "group-1", DiscordRoleID: "role-1"})
	cache.Upsert(SyncedClan{ABGroupID: "group-2", DiscordRoleID: "role-2"})
	if cache.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", cache.Count())
	}

	cache.Remove("group-1")
	if cache.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", cache.Count())
	}
	if _, ok := cache.Get("group-1"); ok {
		t.Fatal("Get(group-1) found removed entry")
	}
}
