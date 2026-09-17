package kv

import (
	"encoding/binary"
	"fmt"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/common"
	"quorumkv/internal/storage"
)

func ttlIndexKey(expireAtUnixNano int64, nsKey []byte) []byte {
	buf := make([]byte, 8+len(nsKey))
	binary.BigEndian.PutUint64(buf[:8], uint64(expireAtUnixNano))
	copy(buf[8:], nsKey)
	return buf
}

func Get(tx *bolt.Tx, namespace string, key []byte) (*Record, error) {
	b := tx.Bucket(storage.BucketRecords)
	nsKey := common.NamespaceKey(namespace, key)
	raw := b.Get(nsKey)
	if raw == nil {
		return nil, common.ErrNotFound
	}
	rec, err := DecodeRecord(raw)
	if err != nil {
		return nil, err
	}
	if rec.Tombstone {
		return nil, common.ErrNotFound
	}
	return rec, nil
}

func GetRaw(tx *bolt.Tx, namespace string, key []byte) (*Record, bool, error) {
	b := tx.Bucket(storage.BucketRecords)
	nsKey := common.NamespaceKey(namespace, key)
	raw := b.Get(nsKey)
	if raw == nil {
		return nil, false, nil
	}
	rec, err := DecodeRecord(raw)
	if err != nil {
		return nil, false, err
	}
	return rec, true, nil
}

func removeTTLIndex(tx *bolt.Tx, rec *Record, nsKey []byte) error {
	if !rec.HasTTL() {
		return nil
	}
	return tx.Bucket(storage.BucketTTLIndex).Delete(ttlIndexKey(rec.ExpireAtUnixNano, nsKey))
}

func Put(tx *bolt.Tx, namespace string, key, value []byte, contentType string, ttlSeconds int64, now int64) (*Record, *Record, error) {
	rev, err := storage.NextRevision(tx)
	if err != nil {
		return nil, nil, err
	}
	return PutAt(tx, namespace, key, value, contentType, ttlSeconds, now, rev)
}

func PutAt(tx *bolt.Tx, namespace string, key, value []byte, contentType string, ttlSeconds int64, now int64, rev uint64) (*Record, *Record, error) {
	b := tx.Bucket(storage.BucketRecords)
	nsKey := common.NamespaceKey(namespace, key)
	var previous *Record
	existing, found, err := GetRaw(tx, namespace, key)
	if err != nil {
		return nil, nil, err
	}
	rec := &Record{
		Namespace:      namespace,
		Key:            key,
		Value:          value,
		Revision:       rev,
		ModRevision:    rev,
		ContentType:    contentType,
		CreateRevision: rev,
	}
	if found && !existing.Tombstone {
		previous = existing
		rec.CreateRevision = existing.CreateRevision
		if err := removeTTLIndex(tx, existing, nsKey); err != nil {
			return nil, nil, err
		}
	} else if found && existing.Tombstone {
		if err := removeTTLIndex(tx, existing, nsKey); err != nil {
			return nil, nil, err
		}
	}
	if ttlSeconds > 0 {
		rec.ExpireAtUnixNano = now + ttlSeconds*1_000_000_000
	}
	encoded, err := EncodeRecord(rec)
	if err != nil {
		return nil, nil, err
	}
	if err := b.Put(nsKey, encoded); err != nil {
		return nil, nil, err
	}
	if rec.HasTTL() {
		if err := tx.Bucket(storage.BucketTTLIndex).Put(ttlIndexKey(rec.ExpireAtUnixNano, nsKey), nsKey); err != nil {
			return nil, nil, err
		}
	}
	return rec, previous, nil
}

func Delete(tx *bolt.Tx, namespace string, key []byte) (tomb *Record, previous *Record, existed bool, err error) {
	_, found, err := GetRaw(tx, namespace, key)
	if err != nil {
		return nil, nil, false, err
	}
	if !found {
		return nil, nil, false, nil
	}
	rev, err := storage.NextRevision(tx)
	if err != nil {
		return nil, nil, false, err
	}
	return DeleteAt(tx, namespace, key, rev)
}

func DeleteAt(tx *bolt.Tx, namespace string, key []byte, rev uint64) (tomb *Record, previous *Record, existed bool, err error) {
	nsKey := common.NamespaceKey(namespace, key)
	existing, found, err := GetRaw(tx, namespace, key)
	if err != nil {
		return nil, nil, false, err
	}
	if !found || existing.Tombstone {
		return nil, nil, false, nil
	}
	if err := removeTTLIndex(tx, existing, nsKey); err != nil {
		return nil, nil, false, err
	}
	tombRec := &Record{
		Namespace:      namespace,
		Key:            key,
		Revision:       rev,
		ModRevision:    rev,
		CreateRevision: existing.CreateRevision,
		Tombstone:      true,
	}
	encoded, err := EncodeRecord(tombRec)
	if err != nil {
		return nil, nil, false, err
	}
	if err := tx.Bucket(storage.BucketRecords).Put(nsKey, encoded); err != nil {
		return nil, nil, false, err
	}
	return tombRec, existing, true, nil
}

func List(tx *bolt.Tx, namespace string, prefix []byte, startAfter []byte, limit int, now int64) ([]*Record, bool, error) {
	b := tx.Bucket(storage.BucketRecords)
	c := b.Cursor()
	basePrefix := common.NamespaceKey(namespace, prefix)
	var seekKey []byte
	if len(startAfter) > 0 {
		seekKey = common.NamespaceKey(namespace, startAfter)
	} else {
		seekKey = basePrefix
	}
	var results []*Record
	truncated := false
	for k, v := c.Seek(seekKey); k != nil; k, v = c.Next() {
		if !common.HasPrefix(k, basePrefix) {
			break
		}
		if len(startAfter) > 0 && string(k) <= string(common.NamespaceKey(namespace, startAfter)) {
			continue
		}
		rec, err := DecodeRecord(v)
		if err != nil {
			return nil, false, err
		}
		if rec.Tombstone || rec.IsExpired(now) {
			continue
		}
		if limit > 0 && len(results) >= limit {
			truncated = true
			break
		}
		results = append(results, rec)
	}
	return results, truncated, nil
}

func ExpireScan(tx *bolt.Tx, now int64, limit int) ([]*Record, error) {
	idx := tx.Bucket(storage.BucketTTLIndex)
	c := idx.Cursor()
	var out []*Record
	for k, nsKey := c.First(); k != nil; k, nsKey = c.Next() {
		if len(k) < 8 {
			continue
		}
		expireAt := int64(binary.BigEndian.Uint64(k[:8]))
		if expireAt > now {
			break
		}
		raw := tx.Bucket(storage.BucketRecords).Get(nsKey)
		if raw == nil {
			continue
		}
		rec, err := DecodeRecord(raw)
		if err != nil {
			return nil, err
		}
		if rec.Tombstone {
			continue
		}
		out = append(out, rec)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func ExpireDelete(tx *bolt.Tx, namespace string, key []byte, expectedRevision uint64) (tomb *Record, previous *Record, deleted bool, err error) {
	nsKey := common.NamespaceKey(namespace, key)
	existing, found, err := GetRaw(tx, namespace, key)
	if err != nil {
		return nil, nil, false, err
	}
	if !found || existing.Tombstone {
		return nil, nil, false, nil
	}
	if expectedRevision != 0 && existing.ModRevision != expectedRevision {
		return nil, nil, false, nil
	}
	if err := removeTTLIndex(tx, existing, nsKey); err != nil {
		return nil, nil, false, err
	}
	rev, err := storage.NextRevision(tx)
	if err != nil {
		return nil, nil, false, err
	}
	tombRec := &Record{
		Namespace:      namespace,
		Key:            key,
		Revision:       rev,
		ModRevision:    rev,
		CreateRevision: existing.CreateRevision,
		Tombstone:      true,
	}
	encoded, err := EncodeRecord(tombRec)
	if err != nil {
		return nil, nil, false, err
	}
	if err := tx.Bucket(storage.BucketRecords).Put(nsKey, encoded); err != nil {
		return nil, nil, false, err
	}
	return tombRec, existing, true, nil
}

func CountAndBytes(tx *bolt.Tx, namespace string, now int64) (int64, int64, error) {
	b := tx.Bucket(storage.BucketRecords)
	c := b.Cursor()
	base := common.NamespaceKey(namespace, nil)
	var count, bytes int64
	for k, v := c.Seek(base); k != nil; k, v = c.Next() {
		if !common.HasPrefix(k, base) {
			break
		}
		rec, err := DecodeRecord(v)
		if err != nil {
			return 0, 0, err
		}
		if rec.Tombstone || rec.IsExpired(now) {
			continue
		}
		count++
		bytes += int64(len(rec.Value))
	}
	return count, bytes, nil
}

var ErrValueTooLarge = fmt.Errorf("kv: value too large")
