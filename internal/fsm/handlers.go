package fsm

import (
	"bytes"
	"fmt"
	"strconv"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/kv"
	"quorumkv/internal/namespace"
	"quorumkv/internal/storage"
)

func toMeta(r *kv.Record, exists bool) command.RecordMeta {
	if r == nil {
		return command.RecordMeta{Exists: exists}
	}
	return command.RecordMeta{
		Namespace:        r.Namespace,
		Key:              r.Key,
		Revision:         r.Revision,
		CreateRevision:   r.CreateRevision,
		ModRevision:      r.ModRevision,
		ExpireAtUnixNano: r.ExpireAtUnixNano,
		ContentType:      r.ContentType,
		Tombstone:        r.Tombstone,
		Exists:           exists,
	}
}

func (f *FSM) validateKeyValue(key, value []byte) error {
	if len(key) == 0 || len(key) > f.storageLimits.MaxKeySize {
		return fmt.Errorf("%w: key size out of bounds", common.ErrInvalidArgument)
	}
	if len(value) > f.storageLimits.MaxValueSize {
		return fmt.Errorf("%w: value size exceeds limit", common.ErrInvalidArgument)
	}
	return nil
}

func (f *FSM) applyPut(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	if err := f.validateKeyValue(cmd.Key, cmd.Value); err != nil {
		return nil, err
	}
	info, err := ensureNamespaceExists(tx, ns)
	if err != nil {
		return nil, err
	}
	existingBefore, foundBefore, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	effectiveExistedBefore := foundBefore && !existingBefore.Tombstone
	keyDelta := int64(0)
	if !effectiveExistedBefore {
		keyDelta = 1
	}
	byteDelta := int64(len(cmd.Value))
	if effectiveExistedBefore {
		byteDelta -= int64(len(existingBefore.Value))
	}
	if err := namespace.CheckQuota(info, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	rec, prev, err := kv.Put(tx, ns, cmd.Key, cmd.Value, cmd.ContentType, cmd.TTLSeconds, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	if _, err := namespace.ApplyDelta(tx, ns, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	res := &command.Result{Metadata: toMeta(rec, true), Previous: toMeta(prev, prev != nil)}
	if prev != nil {
		res.PreviousValue = prev.Value
	}
	return res, nil
}

func (f *FSM) applyDelete(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	tomb, prev, existed, err := kv.Delete(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	if existed {
		if _, err := namespace.ApplyDelta(tx, ns, -1, -int64(len(prev.Value))); err != nil {
			return nil, err
		}
	}
	res := &command.Result{Previous: toMeta(prev, existed)}
	res.Metadata = command.RecordMeta{Namespace: ns, Key: cmd.Key, Exists: existed}
	if existed {
		res.Metadata.Revision = tomb.Revision
		res.Metadata.Tombstone = true
		res.PreviousValue = prev.Value
	}
	return res, nil
}

func (f *FSM) applyBatchMutate(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	if len(cmd.Ops) == 0 {
		return nil, fmt.Errorf("%w: empty batch", common.ErrInvalidArgument)
	}
	if len(cmd.Ops) > f.storageLimits.MaxBatchOps {
		return nil, fmt.Errorf("%w: batch operation count exceeds limit", common.ErrInvalidArgument)
	}
	totalBytes := 0
	seenKeys := make(map[string]bool, len(cmd.Ops))
	for _, op := range cmd.Ops {
		if err := f.validateKeyValue(op.Key, op.Value); err != nil {
			return nil, err
		}
		totalBytes += len(op.Key) + len(op.Value)
		ks := string(op.Key)
		if seenKeys[ks] {
			return nil, fmt.Errorf("%w: duplicate key %s within batch", common.ErrInvalidArgument, common.KeyFingerprint(op.Key))
		}
		seenKeys[ks] = true
	}
	if totalBytes > f.storageLimits.MaxBatchBytes {
		return nil, fmt.Errorf("%w: batch byte size exceeds limit", common.ErrInvalidArgument)
	}
	info, err := ensureNamespaceExists(tx, ns)
	if err != nil {
		return nil, err
	}
	var keyDelta, byteDelta int64
	for _, op := range cmd.Ops {
		existing, found, err := kv.GetRaw(tx, ns, op.Key)
		if err != nil {
			return nil, err
		}
		effectiveExists := found && !existing.Tombstone
		switch op.Type {
		case command.OpPut:
			if !effectiveExists {
				keyDelta++
			} else {
				byteDelta -= int64(len(existing.Value))
			}
			byteDelta += int64(len(op.Value))
		case command.OpDelete:
			if effectiveExists {
				keyDelta--
				byteDelta -= int64(len(existing.Value))
			}
		}
	}
	if err := namespace.CheckQuota(info, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	rev, err := storage.NextRevision(tx)
	if err != nil {
		return nil, err
	}
	var results []command.RecordMeta
	for _, op := range cmd.Ops {
		switch op.Type {
		case command.OpPut:
			rec, _, err := kv.PutAt(tx, ns, op.Key, op.Value, op.ContentType, op.TTLSeconds, cmd.Timestamp, rev)
			if err != nil {
				return nil, err
			}
			results = append(results, toMeta(rec, true))
		case command.OpDelete:
			tomb, _, existed, err := kv.DeleteAt(tx, ns, op.Key, rev)
			if err != nil {
				return nil, err
			}
			if existed {
				results = append(results, toMeta(tomb, false))
			}
		default:
			return nil, fmt.Errorf("%w: unknown op type", common.ErrInvalidArgument)
		}
	}
	if _, err := namespace.ApplyDelta(tx, ns, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	return &command.Result{Results: results, TransactionRevision: rev}, nil
}

func compareCondition(cmd *command.Command, existing *kv.Record, existed bool) bool {
	switch cmd.Condition {
	case command.CasNotExists:
		return !existed
	case command.CasValueHash:
		if !existed {
			return false
		}
		return common.ValueHashHex(existing.Value) == cmd.ExpectedValueHash
	case command.CasModRevision:
		if !existed {
			return false
		}
		return existing.ModRevision == cmd.ExpectedModRevision
	case command.CasValueEquals:
		if !existed {
			return false
		}
		return bytes.Equal(existing.Value, cmd.ExpectedValue)
	default:
		return false
	}
}

func (f *FSM) applyCAS(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	if err := f.validateKeyValue(cmd.Key, cmd.Value); err != nil {
		return nil, err
	}
	info, err := ensureNamespaceExists(tx, ns)
	if err != nil {
		return nil, err
	}
	existing, existed, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	effectiveExists := existed && !existing.Tombstone
	ok := compareCondition(cmd, existing, effectiveExists)
	if !ok {
		return &command.Result{CasSucceeded: false, Metadata: toMeta(existing, effectiveExists)}, nil
	}
	keyDelta := int64(0)
	if !effectiveExists {
		keyDelta = 1
	}
	byteDelta := int64(len(cmd.Value))
	if effectiveExists {
		byteDelta -= int64(len(existing.Value))
	}
	if err := namespace.CheckQuota(info, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	rec, prev, err := kv.Put(tx, ns, cmd.Key, cmd.Value, cmd.ContentType, cmd.TTLSeconds, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	if _, err := namespace.ApplyDelta(tx, ns, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	casRes := &command.Result{CasSucceeded: true, Metadata: toMeta(rec, true), Previous: toMeta(prev, prev != nil), NewRevision: rec.Revision}
	if prev != nil {
		casRes.PreviousValue = prev.Value
	}
	return casRes, nil
}

func (f *FSM) applyCAD(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	existing, existed, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	effectiveExists := existed && !existing.Tombstone
	ok := compareCondition(cmd, existing, effectiveExists)
	if !ok || !effectiveExists {
		return &command.Result{CasSucceeded: false, Metadata: toMeta(existing, effectiveExists)}, nil
	}
	tomb, prev, _, err := kv.Delete(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	if _, err := namespace.ApplyDelta(tx, ns, -1, -int64(len(prev.Value))); err != nil {
		return nil, err
	}
	return &command.Result{CasSucceeded: true, Metadata: toMeta(tomb, false), Previous: toMeta(prev, true), PreviousValue: prev.Value}, nil
}

func (f *FSM) applyIncrement(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	info, err := ensureNamespaceExists(tx, ns)
	if err != nil {
		return nil, err
	}
	existing, existed, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	effectiveExists := existed && !existing.Tombstone
	var current int64
	if effectiveExists {
		current, err = strconv.ParseInt(string(existing.Value), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: existing value is not an integer", common.ErrInvalidArgument)
		}
	}
	newVal := current + cmd.Delta
	newBytes := []byte(strconv.FormatInt(newVal, 10))
	keyDelta := int64(0)
	if !effectiveExists {
		keyDelta = 1
	}
	byteDelta := int64(len(newBytes))
	if effectiveExists {
		byteDelta -= int64(len(existing.Value))
	}
	if err := namespace.CheckQuota(info, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	rec, _, err := kv.Put(tx, ns, cmd.Key, newBytes, "text/plain", cmd.TTLSeconds, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	if _, err := namespace.ApplyDelta(tx, ns, keyDelta, byteDelta); err != nil {
		return nil, err
	}
	return &command.Result{IncrementValue: newVal, Value: newBytes, Metadata: toMeta(rec, true)}, nil
}

func (f *FSM) applyTTLSet(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	existing, existed, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	if !existed || existing.Tombstone {
		return nil, common.ErrNotFound
	}
	rec, _, err := kv.Put(tx, ns, cmd.Key, existing.Value, existing.ContentType, cmd.TTLSeconds, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	return &command.Result{Metadata: toMeta(rec, true), HasTTL: rec.HasTTL()}, nil
}

func (f *FSM) applyTTLRemove(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	ns := namespaceOrDefault(cmd.Namespace, f.namespaceLimits)
	existing, existed, err := kv.GetRaw(tx, ns, cmd.Key)
	if err != nil {
		return nil, err
	}
	if !existed || existing.Tombstone {
		return nil, common.ErrNotFound
	}
	rec, _, err := kv.Put(tx, ns, cmd.Key, existing.Value, existing.ContentType, 0, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	return &command.Result{Metadata: toMeta(rec, true), HasTTL: false}, nil
}

func (f *FSM) applyExpireDelete(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	var results []command.RecordMeta
	nsDelta := make(map[string][2]int64)
	for _, target := range cmd.ExpireTargets {
		tomb, prev, deleted, err := kv.ExpireDelete(tx, target.Namespace, target.Key, target.ExpectedRevision)
		if err != nil {
			return nil, err
		}
		if !deleted {
			continue
		}
		d := nsDelta[target.Namespace]
		d[0]--
		d[1] -= int64(len(prev.Value))
		nsDelta[target.Namespace] = d
		results = append(results, toMeta(tomb, false))
	}
	for ns, d := range nsDelta {
		if _, err := namespace.ApplyDelta(tx, ns, d[0], d[1]); err != nil {
			return nil, err
		}
	}
	return &command.Result{Results: results, TransactionRevision: storage.CurrentRevision(tx)}, nil
}

func (f *FSM) applyCreateNamespace(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	if err := namespace.ValidateName(cmd.Namespace, f.storageLimits.MaxNamespaceLen); err != nil {
		return nil, err
	}
	quota := namespace.Quota{
		MaxKeys:  f.namespaceLimits.MaxKeysPerNS,
		MaxBytes: f.namespaceLimits.MaxBytesPerNS,
	}
	if cmd.NamespaceQuota != nil {
		quota = namespace.Quota{
			MaxKeys:      cmd.NamespaceQuota.MaxKeys,
			MaxBytes:     cmd.NamespaceQuota.MaxBytes,
			MaxKeySize:   cmd.NamespaceQuota.MaxKeySize,
			MaxValueSize: cmd.NamespaceQuota.MaxValueSize,
		}
	}
	rev, err := storage.NextRevision(tx)
	if err != nil {
		return nil, err
	}
	info, err := namespace.Create(tx, cmd.Namespace, quota, rev)
	if err != nil {
		return nil, err
	}
	return &command.Result{Metadata: command.RecordMeta{Namespace: info.Name, Revision: rev, Exists: true}}, nil
}

func (f *FSM) applyDeleteNamespace(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	if err := namespace.Delete(tx, cmd.Namespace, cmd.Force); err != nil {
		return nil, err
	}
	return &command.Result{Metadata: command.RecordMeta{Namespace: cmd.Namespace, Exists: false}}, nil
}

func (f *FSM) applyUpsertToken(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	if cmd.Token == nil {
		return nil, fmt.Errorf("%w: missing token payload", common.ErrInvalidArgument)
	}
	t := &auth.Token{
		TokenID:         cmd.Token.TokenID,
		SecretHash:      cmd.Token.SecretHash,
		Enabled:         cmd.Token.Enabled,
		ExpiresUnixNano: cmd.Token.ExpiresUnixNano,
		Namespaces:      cmd.Token.Namespaces,
		Permissions:     withAuthPermissions(cmd.Token.Permissions),
		CreatedUnixNano: cmd.Token.CreatedUnixNano,
		RevokedUnixNano: cmd.Token.RevokedUnixNano,
	}
	if err := auth.Upsert(tx, t); err != nil {
		return nil, err
	}
	return &command.Result{}, nil
}

func (f *FSM) applyRevokeToken(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	if err := auth.Revoke(tx, cmd.Token.TokenID, cmd.Timestamp); err != nil {
		return nil, err
	}
	return &command.Result{}, nil
}

func (f *FSM) applyIdempotencyCleanup(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	n, err := cleanupIdempotency(tx, cmd.Timestamp)
	if err != nil {
		return nil, err
	}
	return &command.Result{IncrementValue: int64(n)}, nil
}
