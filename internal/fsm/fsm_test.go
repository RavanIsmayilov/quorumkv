package fsm

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"testing"

	"github.com/hashicorp/raft"
	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/config"
	"quorumkv/internal/kv"
	"quorumkv/internal/metrics"
	"quorumkv/internal/namespace"
	"quorumkv/internal/storage"
	"quorumkv/internal/watch"
)

const testNamespace = namespace.DefaultNamespace

type harness struct {
	t       *testing.T
	db      *bolt.DB
	machine *FSM
	index   uint64
}

func newHarness(t *testing.T, quota namespace.Quota) *harness {
	t.Helper()
	dir := t.TempDir()
	if _, err := storage.InitializeNodeDir(dir, "node1", "test"); err != nil {
		t.Fatal(err)
	}
	db, err := storage.OpenKVDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	err = db.Update(func(tx *bolt.Tx) error { return namespace.EnsureDefault(tx, quota, 0) })
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, db: db}
	h.reopen()
	return h
}

func (h *harness) reopen() {
	limits := config.Default()
	registry := watch.NewRegistry(100, 100)
	h.machine = New(h.db, limits.StorageLimits, limits.NamespaceLimits, registry, slog.New(slog.DiscardHandler), metrics.New())
}

func (h *harness) apply(cmd *command.Command) *command.Result {
	h.index++
	return h.applyAt(h.index, cmd)
}

func (h *harness) applyAt(index uint64, cmd *command.Command) *command.Result {
	h.t.Helper()
	data, err := command.Encode(cmd)
	if err != nil {
		h.t.Fatal(err)
	}
	return h.machine.Apply(&raft.Log{Index: index, Data: data}).(*command.Result)
}

func (h *harness) value(key string) string {
	h.t.Helper()
	var value string
	err := h.db.View(func(tx *bolt.Tx) error {
		rec, err := kv.Get(tx, testNamespace, []byte(key))
		if errors.Is(err, common.ErrNotFound) {
			return nil
		}
		if err == nil {
			value = string(rec.Value)
		}
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return value
}

func (h *harness) revision() uint64 {
	var revision uint64
	_ = h.db.View(func(tx *bolt.Tx) error {
		revision = storage.CurrentRevision(tx)
		return nil
	})
	return revision
}

func put(key, value string) *command.Command {
	return &command.Command{Type: command.TypePut, Namespace: testNamespace, Key: []byte(key), Value: []byte(value), Timestamp: 1}
}

func increment(key string) *command.Command {
	return &command.Command{Type: command.TypeIncrement, Namespace: testNamespace, Key: []byte(key), Delta: 1, Timestamp: 1}
}

func TestReplayedLogEntriesAreNotAppliedTwice(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	for range 3 {
		h.apply(increment("hits"))
	}
	h.reopen()
	for index := uint64(1); index <= 3; index++ {
		h.applyAt(index, increment("hits"))
	}
	if got := h.value("hits"); got != "3" {
		t.Fatalf("hits = %s after the log was replayed, want 3", got)
	}
}

func TestIdempotencyKeyIgnoresTheRequestID(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	for attempt := range 2 {
		cmd := increment("hits")
		cmd.ClientIdentity, cmd.IdempotencyKey = "client", "key"
		cmd.RequestID, cmd.Timestamp = "request-"+strconv.Itoa(attempt), int64(attempt+1)
		if res := h.apply(cmd); res.Err != nil {
			t.Fatalf("attempt %d: %v", attempt, res.Err)
		}
	}
	if got := h.value("hits"); got != "1" {
		t.Fatalf("hits = %s after a retried request, want 1", got)
	}
}

func TestIdempotencyKeyRejectsAnotherRequest(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	for i, key := range []string{"a", "b"} {
		cmd := increment(key)
		cmd.ClientIdentity, cmd.IdempotencyKey = "client", "key"
		res := h.apply(cmd)
		if conflict := errors.Is(res.Err, common.ErrIdempotencyConflict); conflict != (i == 1) {
			t.Fatalf("request %d: unexpected result %v", i, res.Err)
		}
	}
}

func TestFailedCommandChangesNothing(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	h.apply(put("a", "1"))
	before := h.revision()
	res := h.apply(&command.Command{Type: command.TypeCreateNamespace, Namespace: testNamespace})
	if !errors.Is(res.Err, common.ErrAlreadyExists) {
		t.Fatalf("got %v, want already exists", res.Err)
	}
	if got := h.revision(); got != before {
		t.Fatalf("revision moved from %d to %d", before, got)
	}
}

func TestOverwriteCountsOnlyTheDifferenceAgainstTheQuota(t *testing.T) {
	h := newHarness(t, namespace.Quota{MaxBytes: 10})
	for _, value := range []string{"12345678", "abcdefgh"} {
		if res := h.apply(put("a", value)); res.Err != nil {
			t.Fatalf("put %q: %v", value, res.Err)
		}
	}
	if res := h.apply(put("b", "12345678")); !errors.Is(res.Err, common.ErrResourceExhausted) {
		t.Fatalf("got %v, want resource exhausted", res.Err)
	}
}

func TestCompareAndDeletePublishesTheNewRevision(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	h.apply(put("a", "1"))
	sub, _, _, _ := h.machine.watchRegistry.Subscribe(watch.Filter{Namespace: testNamespace}, 0)
	defer sub.Close()
	h.apply(&command.Command{
		Type: command.TypeCompareAndDelete, Namespace: testNamespace, Key: []byte("a"),
		Condition: command.CasValueEquals, ExpectedValue: []byte("1"),
	})
	if event := <-sub.Events(); event.Type != watch.EventDelete || event.Revision != 2 {
		t.Fatalf("got event %+v, want a delete at revision 2", event)
	}
}

type memorySink struct{ bytes.Buffer }

func (*memorySink) ID() string    { return "test" }
func (*memorySink) Cancel() error { return nil }
func (*memorySink) Close() error  { return nil }

func TestSnapshotKeepsTheStateOfTheMomentItWasTaken(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	h.apply(put("a", "before"))
	snapshot, err := h.machine.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h.apply(put("a", "after"))
	sink := &memorySink{}
	if err := snapshot.Persist(sink); err != nil {
		t.Fatal(err)
	}
	snapshot.Release()
	if err := h.machine.Restore(io.NopCloser(&sink.Buffer)); err != nil {
		t.Fatal(err)
	}
	if got := h.value("a"); got != "before" {
		t.Fatalf("a = %q after the restore, want before", got)
	}
	h.applyAt(2, put("a", "after"))
	if got := h.value("a"); got != "after" {
		t.Fatalf("a = %q after the log was replayed, want after", got)
	}
}

func TestAppliedIndexSurvivesARestart(t *testing.T) {
	h := newHarness(t, namespace.Quota{})
	h.apply(put("a", "1"))
	h.reopen()
	if h.machine.AppliedIndex() != 1 {
		t.Fatalf("applied index = %d after a restart, want 1", h.machine.AppliedIndex())
	}
}
