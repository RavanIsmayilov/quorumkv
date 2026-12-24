package ttl

import (
	"context"
	"log/slog"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/command"
	"quorumkv/internal/kv"
)

type Metrics interface {
	ObserveExpirationPending(n int)
	IncExpirationCompleted(n int)
}

type Applier interface {
	ApplyCommand(cmd *command.Command) error
}

type Scheduler struct {
	db                 *bolt.DB
	applier            Applier
	interval           time.Duration
	batchSize          int
	clockSkewTolerance time.Duration
	logger             *slog.Logger
	metrics            Metrics

	mu sync.Mutex

	cancel context.CancelFunc
}

func NewScheduler(db *bolt.DB, applier Applier, interval time.Duration, batchSize int, skew time.Duration, logger *slog.Logger, metrics Metrics) *Scheduler {
	return &Scheduler{
		db:                 db,
		applier:            applier,
		interval:           interval,
		batchSize:          batchSize,
		clockSkewTolerance: skew,
		logger:             logger,
		metrics:            metrics,
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go s.run(ctx)
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

func (s *Scheduler) stopLocked() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *Scheduler) run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	now := time.Now().Add(-s.clockSkewTolerance).UnixNano()
	var targets []*kv.Record
	err := s.db.View(func(tx *bolt.Tx) error {
		found, err := kv.ExpireScan(tx, now, s.batchSize)
		if err != nil {
			return err
		}
		targets = found
		return nil
	})
	if err != nil {
		s.logger.Error("ttl scan failed", "error_category", "storage_read")
		return
	}
	if len(targets) == 0 {
		return
	}
	if s.metrics != nil {
		s.metrics.ObserveExpirationPending(len(targets))
	}
	expireTargets := make([]command.ExpireTarget, 0, len(targets))
	for _, r := range targets {
		expireTargets = append(expireTargets, command.ExpireTarget{Namespace: r.Namespace, Key: r.Key, ExpectedRevision: r.ModRevision})
	}
	cmd := &command.Command{
		Type:          command.TypeExpireDelete,
		ExpireTargets: expireTargets,
		Timestamp:     time.Now().UnixNano(),
	}
	if err := s.applier.ApplyCommand(cmd); err != nil {
		s.logger.Warn("ttl expire apply failed", "error_category", "raft_apply")
		return
	}
	if s.metrics != nil {
		s.metrics.IncExpirationCompleted(len(targets))
	}
}
