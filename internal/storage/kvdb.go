package storage

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

const initialMmapSize = 1 << 30

func OpenKVDB(dataDir string) (*bolt.DB, error) {
	path := filepath.Join(KVDir(dataDir), "state.db")
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 2 * time.Second, InitialMmapSize: initialMmapSize})
	if err != nil {
		return nil, fmt.Errorf("storage: open kv db: %w", err)
	}
	if err := db.Update(func(tx *bolt.Tx) error {
		for _, name := range [][]byte{
			BucketRecords, BucketNamespaces, BucketMeta,
			BucketIdempotency, BucketTokens, BucketTTLIndex,
		} {
			if _, err := tx.CreateBucketIfNotExists(name); err != nil {
				return err
			}
		}
		meta := tx.Bucket(BucketMeta)
		if existing := meta.Get(MetaKeySchemaVersion); existing == nil {
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, KVSchemaVersion)
			return meta.Put(MetaKeySchemaVersion, buf)
		} else {
			version := binary.BigEndian.Uint32(existing)
			if version != KVSchemaVersion {
				return fmt.Errorf("%w: kv store schema version %d, binary supports %d", ErrCorrupt, version, KVSchemaVersion)
			}
		}
		return nil
	}); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func CurrentRevision(tx *bolt.Tx) uint64 {
	meta := tx.Bucket(BucketMeta)
	raw := meta.Get(MetaKeyRevision)
	if raw == nil {
		return 0
	}
	return binary.BigEndian.Uint64(raw)
}

func SetRevision(tx *bolt.Tx, rev uint64) error {
	meta := tx.Bucket(BucketMeta)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, rev)
	return meta.Put(MetaKeyRevision, buf)
}

func NextRevision(tx *bolt.Tx) (uint64, error) {
	rev := CurrentRevision(tx) + 1
	if err := SetRevision(tx, rev); err != nil {
		return 0, err
	}
	return rev, nil
}

func AppliedIndex(tx *bolt.Tx) uint64 {
	raw := tx.Bucket(BucketMeta).Get(MetaKeyAppliedIndex)
	if raw == nil {
		return 0
	}
	return binary.BigEndian.Uint64(raw)
}

func SetAppliedIndex(tx *bolt.Tx, index uint64) error {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, index)
	return tx.Bucket(BucketMeta).Put(MetaKeyAppliedIndex, buf)
}
