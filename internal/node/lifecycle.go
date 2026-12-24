package node

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/hashicorp/raft"

	"quorumkv/internal/common"
	"quorumkv/internal/config"
	"quorumkv/internal/raftstore"
	"quorumkv/internal/snapshot"
	"quorumkv/internal/storage"
	"quorumkv/internal/transport"
)

func Bootstrap(cfg *config.Config, logger *slog.Logger) error {
	if !storage.MetadataExists(cfg.DataDir) {
		if _, err := storage.InitializeNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID); err != nil {
			return err
		}
	} else if _, err := storage.ValidateNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID); err != nil {
		return err
	}

	dirLock, err := storage.AcquireDirLock(storage.LockFilePath(cfg.DataDir))
	if err != nil {
		return err
	}
	defer dirLock.Release()

	raftStoreHandle, err := raftstore.Open(storage.RaftDir(cfg.DataDir))
	if err != nil {
		return err
	}
	defer raftStoreHandle.Close()

	if firstIdx, err := raftStoreHandle.FirstIndex(); err != nil {
		return fmt.Errorf("node: read raft log state: %w", err)
	} else if firstIdx != 0 {
		return fmt.Errorf("%w: raft log already has entries", common.ErrClusterAlreadyExists)
	}

	_, snapStore, err := snapshot.Open(storage.SnapshotsDir(cfg.DataDir), cfg.Snapshot.RetentionCount)
	if err != nil {
		return err
	}

	raftTransport, err := transport.NewRaftTransport(cfg, os.Stderr)
	if err != nil {
		return err
	}
	defer raftTransport.Close()

	raftConfig := raftstore.BuildConfig(cfg, logger)
	bootstrapConfig := raft.Configuration{
		Servers: []raft.Server{
			{ID: raft.ServerID(cfg.NodeID), Address: raft.ServerAddress(cfg.RaftAddress), Suffrage: raft.Voter},
		},
	}
	for _, peer := range cfg.Bootstrap.Peers {
		id, addr, ok := splitPeer(peer)
		if !ok {
			return fmt.Errorf("%w: bootstrap peer %q must be in id@raft-address form", common.ErrInvalidArgument, peer)
		}
		bootstrapConfig.Servers = append(bootstrapConfig.Servers, raft.Server{
			ID: raft.ServerID(id), Address: raft.ServerAddress(addr), Suffrage: raft.Voter,
		})
	}

	if err := raft.BootstrapCluster(raftConfig, raftStoreHandle.LogStore(), raftStoreHandle.StableStore(), snapStore, raftTransport, bootstrapConfig); err != nil {
		return fmt.Errorf("node: bootstrap cluster: %w", err)
	}
	logger.Warn("cluster bootstrapped", "node_id", cfg.NodeID, "cluster_id", cfg.ClusterID)
	return nil
}

func splitPeer(peer string) (id, addr string, ok bool) {
	idx := strings.Index(peer, "@")
	if idx <= 0 || idx == len(peer)-1 {
		return "", "", false
	}
	return peer[:idx], peer[idx+1:], true
}

func (n *Node) Shutdown(transferLeadershipFirst bool) error {
	n.raftNode.DeregisterObserver(n.leaderObserver)
	n.stop()
	n.ttlScheduler.Stop()
	n.idempotencyCleanup.Stop()
	n.watchRegistry.CloseAll()

	if transferLeadershipFirst && n.raftNode.State() == raft.Leader {
		future := n.raftNode.LeadershipTransfer()
		_ = future.Error()
	}

	shutdownFuture := n.raftNode.Shutdown()
	if err := shutdownFuture.Error(); err != nil {
		n.logger.Error("raft shutdown error", "error_category", "raft_shutdown")
	}

	if err := n.raftTransport.Close(); err != nil {
		n.logger.Warn("raft transport close error", "error_category", "network")
	}

	if err := n.raftStore.Close(); err != nil {
		n.logger.Warn("raft store close error", "error_category", "storage_close")
	}

	if err := n.db.Close(); err != nil {
		n.logger.Warn("kv db close error", "error_category", "storage_close")
	}

	if err := n.dirLock.Release(); err != nil {
		n.logger.Warn("dir lock release error", "error_category", "storage_close")
	}

	return nil
}
