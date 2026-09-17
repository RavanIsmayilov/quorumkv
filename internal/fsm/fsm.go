package fsm

import (
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"

	"github.com/hashicorp/raft"
	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/config"
	"quorumkv/internal/kv"
	"quorumkv/internal/namespace"
	"quorumkv/internal/watch"
)

type Metrics interface {
	SetKeyCount(namespace string, count int64)
	SetStoredBytes(namespace string, bytes int64)
	IncOperations(opType string, ok bool)
}

type FSM struct {
	db              *bolt.DB
	storageLimits   config.StorageLimits
	namespaceLimits config.NamespaceLimits
	watchRegistry   *watch.Registry
	logger          *slog.Logger
	metrics         Metrics

	appliedIndex atomic.Uint64
}

func New(db *bolt.DB, storageLimits config.StorageLimits, namespaceLimits config.NamespaceLimits, watchRegistry *watch.Registry, logger *slog.Logger, metrics Metrics) *FSM {
	return &FSM{
		db:              db,
		storageLimits:   storageLimits,
		namespaceLimits: namespaceLimits,
		watchRegistry:   watchRegistry,
		logger:          logger,
		metrics:         metrics,
	}
}

func (f *FSM) AppliedIndex() uint64 {
	return f.appliedIndex.Load()
}

func (f *FSM) Apply(log *raft.Log) interface{} {
	cmd, err := command.Decode(log.Data)
	if err != nil {
		f.appliedIndex.Store(log.Index)
		return &command.Result{Err: err}
	}
	var result *command.Result
	err = f.db.Update(func(tx *bolt.Tx) error {
		if rec, replay, lookupErr := lookupIdempotency(tx, cmd); lookupErr != nil {
			return lookupErr
		} else if replay {
			if rec.RequestHash != requestHash(cmd) {
				result = &command.Result{Err: common.ErrIdempotencyConflict}
				return nil
			}
			var decoded command.Result
			if err := decodeResult(rec.Result, &decoded); err != nil {
				return err
			}
			decoded.IdempotentReplay = true
			result = &decoded
			return nil
		}
		res, applyErr := f.dispatch(tx, cmd)
		if applyErr != nil {
			result = &command.Result{Err: applyErr}
			return nil
		}
		result = res
		if err := storeIdempotency(tx, cmd, res, cmd.Timestamp); err != nil {
			return err
		}
		return nil
	})
	f.appliedIndex.Store(log.Index)
	if err != nil {
		f.logger.Error("fsm apply transaction failed", "error_category", "storage_write")
		return &command.Result{Err: err}
	}
	if result.Err == nil {
		f.publishEvents(cmd, result)
	}
	if f.metrics != nil {
		f.metrics.IncOperations(cmd.Type.String(), result.Err == nil)
	}
	return result
}

func (f *FSM) dispatch(tx *bolt.Tx, cmd *command.Command) (*command.Result, error) {
	switch cmd.Type {
	case command.TypePut:
		return f.applyPut(tx, cmd)
	case command.TypeDelete:
		return f.applyDelete(tx, cmd)
	case command.TypeBatchMutate:
		return f.applyBatchMutate(tx, cmd)
	case command.TypeCompareAndSwap:
		return f.applyCAS(tx, cmd)
	case command.TypeCompareAndDelete:
		return f.applyCAD(tx, cmd)
	case command.TypeIncrement:
		return f.applyIncrement(tx, cmd)
	case command.TypeTTLSet, command.TypeTTLUpdate:
		return f.applyTTLSet(tx, cmd)
	case command.TypeTTLRemove:
		return f.applyTTLRemove(tx, cmd)
	case command.TypeExpireDelete:
		return f.applyExpireDelete(tx, cmd)
	case command.TypeCreateNamespace:
		return f.applyCreateNamespace(tx, cmd)
	case command.TypeDeleteNamespace:
		return f.applyDeleteNamespace(tx, cmd)
	case command.TypeUpsertToken:
		return f.applyUpsertToken(tx, cmd)
	case command.TypeRevokeToken:
		return f.applyRevokeToken(tx, cmd)
	case command.TypeIdempotencyCleanup:
		return f.applyIdempotencyCleanup(tx, cmd)
	default:
		return nil, fmt.Errorf("%w: unknown command type %d", common.ErrInvalidArgument, cmd.Type)
	}
}

func (f *FSM) publishEvents(cmd *command.Command, result *command.Result) {
	if f.watchRegistry == nil {
		return
	}
	switch cmd.Type {
	case command.TypePut:
		f.watchRegistry.Publish(watch.Event{
			Namespace: result.Metadata.Namespace, Key: result.Metadata.Key, Type: watch.EventPut,
			Revision: result.Metadata.Revision, TransactionRevision: result.Metadata.Revision,
			Value: cmd.Value, PreviousValue: result.PreviousValue, ExpireAtUnixNano: result.Metadata.ExpireAtUnixNano,
		})
	case command.TypeDelete, command.TypeCompareAndDelete:
		if result.Previous.Exists {
			f.watchRegistry.Publish(watch.Event{
				Namespace: cmd.Namespace, Key: cmd.Key, Type: watch.EventDelete,
				Revision: result.Metadata.Revision, TransactionRevision: result.Metadata.Revision,
				PreviousValue: result.PreviousValue,
			})
		}
	case command.TypeCompareAndSwap:
		if result.CasSucceeded {
			f.watchRegistry.Publish(watch.Event{
				Namespace: cmd.Namespace, Key: cmd.Key, Type: watch.EventPut,
				Revision: result.NewRevision, TransactionRevision: result.NewRevision,
				Value: cmd.Value, PreviousValue: result.PreviousValue,
			})
		}
	case command.TypeIncrement:
		f.watchRegistry.Publish(watch.Event{
			Namespace: cmd.Namespace, Key: cmd.Key, Type: watch.EventIncrement,
			Revision: result.Metadata.Revision, TransactionRevision: result.Metadata.Revision,
			Value: result.Value,
		})
	case command.TypeBatchMutate:
		for _, meta := range result.Results {
			eventType := watch.EventPut
			if meta.Tombstone {
				eventType = watch.EventDelete
			}
			f.watchRegistry.Publish(watch.Event{
				Namespace: cmd.Namespace, Key: meta.Key, Type: eventType,
				Revision: meta.Revision, TransactionRevision: result.TransactionRevision,
			})
		}
	case command.TypeExpireDelete:
		for _, meta := range result.Results {
			f.watchRegistry.Publish(watch.Event{
				Namespace: meta.Namespace, Key: meta.Key, Type: watch.EventExpire,
				Revision: meta.Revision, TransactionRevision: result.TransactionRevision,
			})
		}
	}
}

func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	return newSnapshot(f.db)
}

func (f *FSM) Restore(rc io.ReadCloser) error {
	defer rc.Close()
	return restoreFromReader(f.db, rc)
}

func namespaceOrDefault(ns string, limits config.NamespaceLimits) string {
	if ns == "" {
		return limits.DefaultNamespace
	}
	return ns
}

func ensureNamespaceExists(tx *bolt.Tx, ns string) (*namespace.Info, error) {
	info, err := namespace.Get(tx, ns)
	if err != nil {
		return nil, fmt.Errorf("%w: namespace %q does not exist", common.ErrNotFound, ns)
	}
	return info, nil
}

func withAuthPermissions(perms []string) []auth.Permission {
	out := make([]auth.Permission, 0, len(perms))
	for _, p := range perms {
		out = append(out, auth.Permission(p))
	}
	return out
}
