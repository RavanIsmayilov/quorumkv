package fsm

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/kv"
	"quorumkv/internal/storage"
)

const restoreCommitBatch = 500

func restoreFromReader(db *bolt.DB, rc io.Reader) error {
	tempFile, err := os.CreateTemp("", "quorumkv-restore-*.db")
	if err != nil {
		return fmt.Errorf("fsm: create restore staging file: %w", err)
	}
	tempPath := tempFile.Name()
	tempFile.Close()
	defer os.Remove(tempPath)

	stagingDB, err := bolt.Open(tempPath, 0o600, nil)
	if err != nil {
		return fmt.Errorf("fsm: open restore staging db: %w", err)
	}

	scanner := bufio.NewScanner(rc)
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)

	if !scanner.Scan() {
		stagingDB.Close()
		return fmt.Errorf("fsm: restore payload missing header")
	}
	var header payloadHeader
	if err := json.Unmarshal(scanner.Bytes(), &header); err != nil {
		stagingDB.Close()
		return fmt.Errorf("fsm: restore header decode: %w", err)
	}
	if header.SchemaVersion == 0 || header.SchemaVersion > payloadSchemaVersion {
		stagingDB.Close()
		return fmt.Errorf("fsm: restore unsupported schema version %d", header.SchemaVersion)
	}

	tx, err := stagingDB.Begin(true)
	if err != nil {
		stagingDB.Close()
		return err
	}
	count := 0
	for scanner.Scan() {
		var line payloadLine
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			tx.Rollback()
			stagingDB.Close()
			return fmt.Errorf("fsm: restore line decode: %w", err)
		}
		key, err := base64.StdEncoding.DecodeString(line.Key)
		if err != nil {
			tx.Rollback()
			stagingDB.Close()
			return err
		}
		value, err := base64.StdEncoding.DecodeString(line.Value)
		if err != nil {
			tx.Rollback()
			stagingDB.Close()
			return err
		}
		b, err := tx.CreateBucketIfNotExists([]byte(line.Bucket))
		if err != nil {
			tx.Rollback()
			stagingDB.Close()
			return err
		}
		if err := b.Put(key, value); err != nil {
			tx.Rollback()
			stagingDB.Close()
			return err
		}
		count++
		if count%restoreCommitBatch == 0 {
			if err := tx.Commit(); err != nil {
				stagingDB.Close()
				return err
			}
			tx, err = stagingDB.Begin(true)
			if err != nil {
				stagingDB.Close()
				return err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		tx.Rollback()
		stagingDB.Close()
		return fmt.Errorf("fsm: restore scan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		stagingDB.Close()
		return err
	}

	if err := activateRestoredState(db, stagingDB); err != nil {
		stagingDB.Close()
		return err
	}
	return stagingDB.Close()
}

func activateRestoredState(db *bolt.DB, staging *bolt.DB) error {
	return db.Update(func(tx *bolt.Tx) error {
		for _, bucketName := range append(snapshotBuckets, storage.BucketTTLIndex) {
			if err := tx.DeleteBucket(bucketName); err != nil && err != bolt.ErrBucketNotFound {
				return err
			}
			if _, err := tx.CreateBucket(bucketName); err != nil {
				return err
			}
		}
		return staging.View(func(stx *bolt.Tx) error {
			for _, bucketName := range snapshotBuckets {
				sb := stx.Bucket(bucketName)
				if sb == nil {
					continue
				}
				dbBucket := tx.Bucket(bucketName)
				c := sb.Cursor()
				for k, v := c.First(); k != nil; k, v = c.Next() {
					if err := dbBucket.Put(append([]byte{}, k...), append([]byte{}, v...)); err != nil {
						return err
					}
				}
			}
			return rebuildTTLIndex(tx)
		})
	})
}

func rebuildTTLIndex(tx *bolt.Tx) error {
	records := tx.Bucket(storage.BucketRecords)
	ttlIdx := tx.Bucket(storage.BucketTTLIndex)
	c := records.Cursor()
	for k, v := c.First(); k != nil; k, v = c.Next() {
		rec, err := kv.DecodeRecord(v)
		if err != nil {
			return err
		}
		if rec.Tombstone || !rec.HasTTL() {
			continue
		}
		buf := make([]byte, 8+len(k))
		binary.BigEndian.PutUint64(buf[:8], uint64(rec.ExpireAtUnixNano))
		copy(buf[8:], k)
		if err := ttlIdx.Put(buf, k); err != nil {
			return err
		}
	}
	return nil
}
