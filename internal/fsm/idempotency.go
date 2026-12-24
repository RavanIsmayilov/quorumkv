package fsm

import (
	"encoding/json"
	"fmt"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/storage"
)

type idempotencyRecord struct {
	RequestHash string          `json:"request_hash"`
	Result      json.RawMessage `json:"result"`
	CreatedAt   int64           `json:"created_at"`
}

func idempotencyKey(clientIdentity, key string) []byte {
	return []byte(clientIdentity + "\x00" + key)
}

func requestHash(cmd *command.Command) string {
	clone := *cmd
	clone.CommandID = ""
	clone.RequestID = ""
	clone.Timestamp = 0
	data, _ := json.Marshal(clone)
	return fmt.Sprintf("%x", data)
}

func lookupIdempotency(tx *bolt.Tx, cmd *command.Command) (*idempotencyRecord, bool, error) {
	if cmd.ClientIdentity == "" || cmd.IdempotencyKey == "" {
		return nil, false, nil
	}
	raw := tx.Bucket(storage.BucketIdempotency).Get(idempotencyKey(cmd.ClientIdentity, cmd.IdempotencyKey))
	if raw == nil {
		return nil, false, nil
	}
	var rec idempotencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, false, fmt.Errorf("fsm: decode idempotency record: %w", err)
	}
	return &rec, true, nil
}

func replayIdempotent(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	rec, found, err := lookupIdempotency(tx, cmd)
	if err != nil || !found {
		return nil, err
	}
	if rec.RequestHash != requestHash(cmd) {
		return nil, common.ErrIdempotencyConflict
	}
	var result command.Result
	if err := decodeResult(rec.Result, &result); err != nil {
		return nil, err
	}
	result.IdempotentReplay = true
	return &result, nil
}

func storeIdempotency(tx *bolt.Tx, cmd *command.Command, result any, now int64) error {
	if cmd.ClientIdentity == "" || cmd.IdempotencyKey == "" {
		return nil
	}
	payload, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("fsm: encode idempotency result: %w", err)
	}
	rec := idempotencyRecord{RequestHash: requestHash(cmd), Result: payload, CreatedAt: now}
	data, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("fsm: encode idempotency record: %w", err)
	}
	return tx.Bucket(storage.BucketIdempotency).Put(idempotencyKey(cmd.ClientIdentity, cmd.IdempotencyKey), data)
}

func decodeResult(raw json.RawMessage, out *command.Result) error {
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("fsm: decode idempotent result: %w", err)
	}
	return nil
}

func cleanupIdempotency(tx *bolt.Tx, olderThanUnixNano int64) (int, error) {
	b := tx.Bucket(storage.BucketIdempotency)
	c := b.Cursor()
	var toDelete [][]byte
	for k, v := c.First(); k != nil; k, v = c.Next() {
		var rec idempotencyRecord
		if err := json.Unmarshal(v, &rec); err != nil {
			continue
		}
		if rec.CreatedAt < olderThanUnixNano {
			toDelete = append(toDelete, append([]byte{}, k...))
		}
	}
	for _, k := range toDelete {
		if err := b.Delete(k); err != nil {
			return 0, err
		}
	}
	return len(toDelete), nil
}
