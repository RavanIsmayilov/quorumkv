package storage

import (
	"fmt"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

type Report struct {
	Metadata     *NodeMetadata  `json:"metadata"`
	Revision     uint64         `json:"revision"`
	AppliedIndex uint64         `json:"applied_index"`
	Buckets      map[string]int `json:"buckets"`
}

func Inspect(dataDir string) (*Report, error) {
	metadata, err := ReadMetadata(dataDir)
	if err != nil {
		return nil, err
	}
	report := &Report{Metadata: metadata, Buckets: make(map[string]int)}
	err = viewReadOnly(dataDir, func(tx *bolt.Tx) error {
		report.Revision = CurrentRevision(tx)
		report.AppliedIndex = AppliedIndex(tx)
		return tx.ForEach(func(name []byte, bucket *bolt.Bucket) error {
			report.Buckets[string(name)] = bucket.Stats().KeyN
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}

func Verify(dataDir string) error {
	if _, err := ReadMetadata(dataDir); err != nil {
		return err
	}
	return viewReadOnly(dataDir, func(tx *bolt.Tx) error {
		var first error
		for err := range tx.Check() {
			if first == nil {
				first = fmt.Errorf("%w: %v", ErrCorrupt, err)
			}
		}
		return first
	})
}

func viewReadOnly(dataDir string, read func(tx *bolt.Tx) error) error {
	path := filepath.Join(KVDir(dataDir), "state.db")
	db, err := bolt.Open(path, 0o600, &bolt.Options{ReadOnly: true, Timeout: 2 * time.Second})
	if err != nil {
		return fmt.Errorf("storage: open %s read-only: %w", path, err)
	}
	defer db.Close()
	return db.View(read)
}
