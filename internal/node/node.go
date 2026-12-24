package node

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/hashicorp/raft"
	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/cluster"
	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/config"
	"quorumkv/internal/fsm"
	"quorumkv/internal/metrics"
	"quorumkv/internal/namespace"
	"quorumkv/internal/raftstore"
	"quorumkv/internal/snapshot"
	"quorumkv/internal/storage"
	"quorumkv/internal/transport"
	"quorumkv/internal/ttl"
	"quorumkv/internal/watch"
)

type Node struct {
	cfg     *config.Config
	logger  *slog.Logger
	metrics *metrics.Metrics

	dirLock *storage.DirLock
	db      *bolt.DB

	raftStore       *raftstore.Store
	snapshotManager *snapshot.Manager
	raftTransport   *raft.NetworkTransport
	raftNode        *raft.Raft
	fsm             *fsm.FSM

	watchRegistry      *watch.Registry
	ttlScheduler       *ttl.Scheduler
	idempotencyCleanup *idempotencyCleaner
	clusterService     *cluster.Service
	authenticator      *auth.Authenticator

	leaderObserver *raft.Observer
	leaderCh       chan raft.Observation
	stop           context.CancelFunc
}

func Open(cfg *config.Config, logger *slog.Logger, m *metrics.Metrics) (*Node, error) {
	dirLock, err := storage.AcquireDirLock(storage.LockFilePath(cfg.DataDir))
	if err != nil {
		return nil, err
	}
	if _, err := storage.ValidateNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID); err != nil {
		dirLock.Release()
		return nil, err
	}
	db, err := storage.OpenKVDB(cfg.DataDir)
	if err != nil {
		dirLock.Release()
		return nil, err
	}
	if err := db.Update(func(tx *bolt.Tx) error {
		quota := namespace.Quota{MaxKeys: cfg.NamespaceLimits.MaxKeysPerNS, MaxBytes: cfg.NamespaceLimits.MaxBytesPerNS}
		return namespace.EnsureDefault(tx, quota, storage.CurrentRevision(tx))
	}); err != nil {
		db.Close()
		dirLock.Release()
		return nil, err
	}

	watchRegistry := watch.NewRegistry(cfg.Watch.RetainedEvents, cfg.Watch.ClientBuffer)
	watchRegistry.SetHooks(func() {
		if m != nil {
			m.IncSlowConsumerDisconnect()
		}
	}, nil)

	machine := fsm.New(db, cfg.StorageLimits, cfg.NamespaceLimits, watchRegistry, logger, m)

	raftStoreHandle, err := raftstore.Open(storage.RaftDir(cfg.DataDir))
	if err != nil {
		db.Close()
		dirLock.Release()
		return nil, err
	}

	snapMgr, snapStore, err := snapshot.Open(storage.SnapshotsDir(cfg.DataDir), cfg.Snapshot.RetentionCount)
	if err != nil {
		raftStoreHandle.Close()
		db.Close()
		dirLock.Release()
		return nil, err
	}

	raftTransport, err := transport.NewRaftTransport(cfg, os.Stderr)
	if err != nil {
		raftStoreHandle.Close()
		db.Close()
		dirLock.Release()
		return nil, err
	}

	raftConfig := raftstore.BuildConfig(cfg, logger)
	raftNode, err := raft.NewRaft(raftConfig, machine, raftStoreHandle.LogStore(), raftStoreHandle.StableStore(), snapStore, raftTransport)
	if err != nil {
		raftStoreHandle.Close()
		db.Close()
		dirLock.Release()
		return nil, fmt.Errorf("node: create raft: %w", err)
	}

	n := &Node{
		cfg:             cfg,
		logger:          logger,
		metrics:         m,
		dirLock:         dirLock,
		db:              db,
		raftStore:       raftStoreHandle,
		snapshotManager: snapMgr,
		raftTransport:   raftTransport,
		raftNode:        raftNode,
		fsm:             machine,
		watchRegistry:   watchRegistry,
		clusterService:  cluster.NewService(raftNode, cfg.RaftTimeouts.ApplyTimeout),
		authenticator:   auth.NewAuthenticator(db, cfg.Auth.Enabled),
	}

	n.ttlScheduler = ttl.NewScheduler(db, n, cfg.TTL.ScanInterval, cfg.TTL.BatchSize, cfg.TTL.ClockSkewTolerance, logger, m)
	n.idempotencyCleanup = newIdempotencyCleaner(n, 24*time.Hour, cfg.TTL.ScanInterval*10)

	n.leaderCh = make(chan raft.Observation, 8)
	n.leaderObserver = raft.NewObserver(n.leaderCh, true, func(o *raft.Observation) bool {
		switch o.Data.(type) {
		case raft.LeaderObservation, raft.FailedHeartbeatObservation, raft.ResumedHeartbeatObservation:
			return true
		default:
			return false
		}
	})
	raftNode.RegisterObserver(n.leaderObserver)
	ctx, stop := context.WithCancel(context.Background())
	n.stop = stop
	go n.watchLeadership(ctx)
	if m != nil {
		go n.reportTelemetry(ctx)
	}

	return n, nil
}

func (n *Node) ApplyCommand(cmd *command.Command) error {
	_, err := n.ApplyCommandResult(cmd)
	return err
}

func (n *Node) ApplyCommandResult(cmd *command.Command) (*command.Result, error) {
	if n.raftNode.State() != raft.Leader {
		return nil, common.ErrNotLeader
	}
	data, err := command.Encode(cmd)
	if err != nil {
		return nil, err
	}
	future := n.raftNode.Apply(data, n.cfg.RaftTimeouts.ApplyTimeout)
	if err := future.Error(); err != nil {
		return nil, translateRaftError(err)
	}
	res, ok := future.Response().(*command.Result)
	if !ok {
		return nil, fmt.Errorf("node: unexpected apply response type")
	}
	if res.Err != nil {
		return nil, res.Err
	}
	return res, nil
}

func (n *Node) watchLeadership(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case observation := <-n.leaderCh:
			n.clusterService.Observe(observation.Data)
			if leader, ok := observation.Data.(raft.LeaderObservation); ok {
				n.onLeaderChange(leader)
			}
		}
	}
}

func (n *Node) onLeaderChange(leaderObs raft.LeaderObservation) {
	if n.metrics != nil {
		n.metrics.RaftLeaderChanges.Inc()
	}
	isLeader := string(leaderObs.LeaderID) == n.cfg.NodeID
	if isLeader {
		n.logger.Info("became leader", "leader_id", string(leaderObs.LeaderID))
		n.ttlScheduler.Start()
		n.idempotencyCleanup.Start()
		go n.maybeBootstrapAdminToken()
	} else {
		n.ttlScheduler.Stop()
		n.idempotencyCleanup.Stop()
	}
}

func (n *Node) Raft() *raft.Raft                   { return n.raftNode }
func (n *Node) RaftStore() *raftstore.Store        { return n.raftStore }
func (n *Node) DB() *bolt.DB                       { return n.db }
func (n *Node) Config() *config.Config             { return n.cfg }
func (n *Node) Cluster() *cluster.Service          { return n.clusterService }
func (n *Node) Auth() *auth.Authenticator          { return n.authenticator }
func (n *Node) WatchRegistry() *watch.Registry     { return n.watchRegistry }
func (n *Node) SnapshotManager() *snapshot.Manager { return n.snapshotManager }
func (n *Node) FSM() *fsm.FSM                      { return n.fsm }
func (n *Node) Logger() *slog.Logger               { return n.logger }
func (n *Node) Metrics() *metrics.Metrics          { return n.metrics }
