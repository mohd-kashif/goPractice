package mongopactice

type KVStore interface {
	Set(key string, value string)
	Get(key string) (string, bool)
	Delete(key string)
	Snapshot() int64
	GetSnapshot(snapshotID int64) (map[string]string, bool)
}
