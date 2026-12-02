package syncmongo

import (
	"sync"
	"sync/atomic"
)

type KeyValueStore interface {
	Set(key string, value string)
	Get(key string) (string, bool)
	Delete(key string)
	Snapshot() int64
	GetSnapshot(snapshotID int64) (map[string]string, bool)
}

type Item struct {
	snapShotID int64
	value      string

	// FIX:
	// A deleted key must remain in version history
	// so older snapshots can still access its value.
	//
	// deleted=true represents a tombstone.
	deleted bool
}

type KeyValueStoreWithSnapshot struct {
	// This protects:
	// - the store map
	// - per-key version histories
	// - snapshot creation
	//
	// NOTE:
	// Your comments mentioned "per key locks", but
	// the implementation actually uses one global lock.
	globalLock sync.Mutex

	// NOTE:
	// Atomic isn't necessary because all accesses are
	// protected by globalLock.
	//
	// Keeping it here to preserve your original design.
	//
	// This ID represents the CURRENT generation.
	// Snapshot() returns this ID, then increments it.
	currentSnapshotID atomic.Int64

	store map[string][]Item
}

func NewKeyValueStoreWithSnapshot() *KeyValueStoreWithSnapshot {
	return &KeyValueStoreWithSnapshot{
		store: make(map[string][]Item),
	}
}

// --------------------------------------------------
// SET
// --------------------------------------------------

func (kv *KeyValueStoreWithSnapshot) Set(
	key string,
	value string,
) {
	kv.globalLock.Lock()
	defer kv.globalLock.Unlock()

	currentID := kv.currentSnapshotID.Load()

	history, exists := kv.store[key]

	if !exists {
		kv.store[key] = []Item{
			{
				snapShotID: currentID,
				value:      value,
				deleted:    false,
			},
		}
		return
	}

	lastIndex := len(history) - 1

	if history[lastIndex].snapShotID == currentID {
		// Your original optimization was correct:
		// multiple updates in the same generation
		// don't require multiple history entries.
		//
		// FIX:
		// If this key was previously deleted in the
		// same generation, Set() must recreate it.
		history[lastIndex].value = value
		history[lastIndex].deleted = false

		return
	}

	// MISTAKE:
	// history = append(history, item)
	//
	// You didn't assign the new slice back to the map.
	//
	// append() may allocate a new backing array.
	// The map could still reference the old slice.
	//
	// FIX:
	// Save the updated history back into kv.store.

	history = append(history, Item{
		snapShotID: currentID,
		value:      value,
		deleted:    false,
	})

	kv.store[key] = history
}

// --------------------------------------------------
// GET
// --------------------------------------------------

func (kv *KeyValueStoreWithSnapshot) Get(
	key string,
) (string, bool) {
	kv.globalLock.Lock()
	defer kv.globalLock.Unlock()

	history, exists := kv.store[key]

	if !exists {
		return "", false
	}

	latest := history[len(history)-1]

	// FIX:
	// The latest version might be a tombstone.
	// A deleted key should not be returned.
	if latest.deleted {
		return "", false
	}

	return latest.value, true
}

// --------------------------------------------------
// DELETE
// --------------------------------------------------

func (kv *KeyValueStoreWithSnapshot) Delete(key string) {
	kv.globalLock.Lock()
	defer kv.globalLock.Unlock()

	history, exists := kv.store[key]

	if !exists {
		return
	}

	lastIndex := len(history) - 1

	// Deleting an already deleted key is a no-op.
	if history[lastIndex].deleted {
		return
	}

	currentID := kv.currentSnapshotID.Load()

	if history[lastIndex].snapShotID == currentID {
		// FIX:
		// We can modify this version because it belongs
		// to the CURRENT generation.
		//
		// No snapshot has captured this generation yet.
		//
		// Example:
		// Set(A, 1)
		// Delete(A)
		// Snapshot() -> A should not exist.
		history[lastIndex].deleted = true
		history[lastIndex].value = ""

		return
	}

	// MISTAKE:
	// Your original Delete() modified the last
	// historical version directly:
	//
	// history[lastIndex].deleted = true
	//
	// That could change an ALREADY CREATED snapshot.
	//
	// FIX:
	// Append a new tombstone for the current generation.
	//
	// Example:
	// Set(A, 1)
	// Snapshot() -> S0
	// Delete(A)
	//
	// History:
	// [(S0, 1, false), (S1, "", true)]
	//
	// S0 still sees A=1.
	// The current store sees A as deleted.

	history = append(history, Item{
		snapShotID: currentID,
		deleted:    true,
	})

	kv.store[key] = history
}

// --------------------------------------------------
// SNAPSHOT
// --------------------------------------------------

func (kv *KeyValueStoreWithSnapshot) Snapshot() int64 {
	kv.globalLock.Lock()
	defer kv.globalLock.Unlock()

	// Your original approach was correct.
	//
	// We do NOT copy the entire map.
	// We simply record the current generation.
	//
	// All future mutations belong to the next generation.

	snapshotID := kv.currentSnapshotID.Load()

	kv.currentSnapshotID.Add(1)

	return snapshotID
}

// --------------------------------------------------
// GET SNAPSHOT
// --------------------------------------------------

func (kv *KeyValueStoreWithSnapshot) GetSnapshot(
	snapshotID int64,
) (map[string]string, bool) {
	kv.globalLock.Lock()
	defer kv.globalLock.Unlock()

	// MISTAKE:
	// if snapshotID > currentSnapshotID
	//
	// If currentSnapshotID=3, valid snapshots
	// are 0, 1 and 2.
	//
	// ID=3 has not been created yet.
	//
	// FIX:
	// Reject negative IDs and IDs >= currentSnapshotID.

	if snapshotID < 0 ||
		snapshotID >= kv.currentSnapshotID.Load() {
		return nil, false
	}

	snapshot := make(map[string]string)

	for key, history := range kv.store {
		// Find the latest version whose generation
		// is <= requested snapshot ID.
		index := kv.binarySearch(history, snapshotID)

		// FIX:
		// index=-1 means the key didn't exist
		// when this snapshot was created.
		//
		// Example:
		// Snapshot() -> S0
		// Set(A, 1)
		//
		// GetSnapshot(S0) must not contain A.
		if index == -1 {
			continue
		}

		item := history[index]

		// FIX:
		// If the historical version is a tombstone,
		// the key did not exist at this snapshot.
		if item.deleted {
			continue
		}

		snapshot[key] = item.value
	}

	// Return a new map so callers cannot mutate
	// the store's internal history.
	return snapshot, true
}

// --------------------------------------------------
// BINARY SEARCH
// --------------------------------------------------

// binarySearch returns the index of the latest version
// whose snapShotID <= requested snapshotID.
//
// Returns -1 if the key didn't exist at that snapshot.
//
// Example:
//
// History IDs: [0, 3, 7]
//
// Search(0) -> index 0
// Search(2) -> index 0
// Search(3) -> index 1
// Search(5) -> index 1
// Search(7) -> index 2
// Search(9) -> index 2
// Search(-1) -> -1

func (kv *KeyValueStoreWithSnapshot) binarySearch(
	history []Item,
	snapshotID int64,
) int {
	left := 0
	right := len(history) - 1

	// MISTAKE 1:
	// You calculated:
	//
	// mid = (right - left) / 2
	//
	// This ignores the left offset.
	//
	// FIX:
	// mid = left + (right-left)/2

	// MISTAKE 2:
	// You returned 'left' when no exact match existed.
	//
	// But 'left' is the insertion position for a
	// future version, not necessarily the historical
	// version that was active at the requested snapshot.
	//
	// FIX:
	// Track the greatest index whose ID <= snapshotID.

	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if history[mid].snapShotID <= snapshotID {
			result = mid

			// There might be a later valid version.
			left = mid + 1
		} else {
			// This version is newer than the snapshot.
			right = mid - 1
		}
	}

	return result
}
