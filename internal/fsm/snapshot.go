package fsm

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/hashicorp/raft"
	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/storage"
)

const payloadSchemaVersion uint32 = 1

type payloadHeader struct {
	SchemaVersion   uint32 `json:"schema_version"`
	GlobalRevision  uint64 `json:"global_revision"`
	CreatedUnixNano int64  `json:"created_unix_nano"`
}

type payloadLine struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

var snapshotBuckets = [][]byte{
	storage.BucketNamespaces,
	storage.BucketMeta,
	storage.BucketRecords,
	storage.BucketTokens,
	storage.BucketIdempotency,
}

type fsmSnapshot struct {
	tx *bolt.Tx
}

func newSnapshot(db *bolt.DB) (*fsmSnapshot, error) {
	tx, err := db.Begin(false)
	if err != nil {
		return nil, fmt.Errorf("fsm: open snapshot transaction: %w", err)
	}
	return &fsmSnapshot{tx: tx}, nil
}

func (s *fsmSnapshot) Persist(sink raft.SnapshotSink) error {
	err := writePayload(s.tx, sink)
	if err != nil {
		sink.Cancel()
		return fmt.Errorf("fsm: snapshot persist: %w", err)
	}
	return sink.Close()
}

func writePayload(tx *bolt.Tx, sink io.Writer) error {
	w := bufio.NewWriterSize(sink, 64*1024)
	header := payloadHeader{
		SchemaVersion:   payloadSchemaVersion,
		GlobalRevision:  storage.CurrentRevision(tx),
		CreatedUnixNano: time.Now().UnixNano(),
	}
	headerBytes, err := json.Marshal(header)
	if err != nil {
		return err
	}
	if _, err := w.Write(headerBytes); err != nil {
		return err
	}
	if err := w.WriteByte('\n'); err != nil {
		return err
	}
	for _, bucketName := range snapshotBuckets {
		b := tx.Bucket(bucketName)
		if b == nil {
			continue
		}
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			line := payloadLine{
				Bucket: string(bucketName),
				Key:    base64.StdEncoding.EncodeToString(k),
				Value:  base64.StdEncoding.EncodeToString(v),
			}
			lineBytes, err := json.Marshal(line)
			if err != nil {
				return err
			}
			if _, err := w.Write(lineBytes); err != nil {
				return err
			}
			if err := w.WriteByte('\n'); err != nil {
				return err
			}
		}
	}
	return w.Flush()
}

func (s *fsmSnapshot) Release() {
	_ = s.tx.Rollback()
}
