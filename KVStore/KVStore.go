package kvstore

import "sync"

type KVStore interface {
	Set(key string, value string)
	Get(key string) (string, bool)
	Delete(key string)
	Snapshot() int64
	GetSnapshot(snapshotID int64) (map[string]string, bool)
}

type item struct {
	snapshotID int64
	value      string
	deleted    bool
}

type KeyValueStore struct {
	store      map[string][]item
	mu         sync.RWMutex
	snapshotID int64 // Next snapshot ID to issue
}

func NewKeyValueStore() *KeyValueStore {
	return &KeyValueStore{
		store: make(map[string][]item),
	}
}

func (kv *KeyValueStore) Snapshot() int64 {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	// Return the current ID, then increment it.
	// The current state is represented by this generation.
	id := kv.snapshotID
	kv.snapshotID++
	return id
}

func (kv *KeyValueStore) Set(key string, value string) {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	history := kv.store[key]
	generation := kv.snapshotID

	// If this key already has a version in the current generation,
	// update that version rather than appending another one.
	if len(history) > 0 &&
		history[len(history)-1].snapshotID == generation {
		last := len(history) - 1
		history[last].value = value
		history[last].deleted = false // Important when recreating a deleted key.
		kv.store[key] = history
		return
	}

	// Otherwise, add a new version for this generation.
	history = append(history, item{
		snapshotID: generation,
		value:      value,
		deleted:    false,
	})

	// Persist the updated slice header in the map.
	kv.store[key] = history
}

func (kv *KeyValueStore) Get(key string) (string, bool) {
	kv.mu.RLock()
	defer kv.mu.RUnlock()

	history := kv.store[key]
	if len(history) == 0 {
		return "", false
	}

	// The latest version determines the current state.
	last := history[len(history)-1]
	if last.deleted {
		return "", false
	}

	return last.value, true
}

func (kv *KeyValueStore) Delete(key string) {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	history := kv.store[key]
	if len(history) == 0 {
		return
	}

	last := len(history) - 1

	// Deleting an already deleted key is a no-op.
	if history[last].deleted {
		return
	}

	generation := kv.snapshotID

	// If the current generation already has a version for this key,
	// turn that version into a tombstone. This avoids duplicate
	// versions for the same key in the same generation.
	if history[last].snapshotID == generation {
		history[last].deleted = true
		history[last].value = ""
		kv.store[key] = history
		return
	}

	// Preserve previous versions and append a deletion marker.
	history = append(history, item{
		snapshotID: generation,
		deleted:    true,
	})

	kv.store[key] = history
}

func (kv *KeyValueStore) GetSnapshot(
	snapshotID int64,
) (map[string]string, bool) {
	kv.mu.RLock()
	defer kv.mu.RUnlock()

	// IDs range from 0 to snapshotID-1.
	// snapshotID itself is the next ID, so it is not yet valid.
	if snapshotID < 0 || snapshotID >= kv.snapshotID {
		return nil, false
	}

	snapshot := make(map[string]string)

	for key, history := range kv.store {
		// Find the newest version that existed at this snapshot.
		index := kv.binarySearch(history, snapshotID)
		if index == -1 {
			continue
		}

		version := history[index]

		// A tombstone means the key was deleted at this snapshot.
		if version.deleted {
			continue
		}

		snapshot[key] = version.value
	}

	// This is a new map, so callers can modify it without changing
	// the store or any other snapshot result.
	return snapshot, true
}

// binarySearch returns the index of the rightmost version whose
// snapshotID is <= the requested snapshot ID.
func (kv *KeyValueStore) binarySearch(
	history []item,
	snapshotID int64,
) int {
	left, right := 0, len(history)-1
	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if history[mid].snapshotID <= snapshotID {
			result = mid
			left = mid + 1 // Search for a newer eligible version.
		} else {
			right = mid - 1
		}
	}

	return result
}
