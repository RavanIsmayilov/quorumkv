package raftstore

import (
	"io"
	"log/slog"

	"github.com/hashicorp/raft"

	"quorumkv/internal/config"
)

func BuildConfig(cfg *config.Config, logger *slog.Logger) *raft.Config {
	rc := raft.DefaultConfig()
	rc.LocalID = raft.ServerID(cfg.NodeID)
	if cfg.RaftTimeouts.HeartbeatTimeout > 0 {
		rc.HeartbeatTimeout = cfg.RaftTimeouts.HeartbeatTimeout
	}
	if cfg.RaftTimeouts.ElectionTimeout > 0 {
		rc.ElectionTimeout = cfg.RaftTimeouts.ElectionTimeout
	}
	if cfg.RaftTimeouts.CommitTimeout > 0 {
		rc.CommitTimeout = cfg.RaftTimeouts.CommitTimeout
	}
	if cfg.RaftTimeouts.LeaderLeaseTimeout > 0 {
		rc.LeaderLeaseTimeout = cfg.RaftTimeouts.LeaderLeaseTimeout
	}
	if cfg.Snapshot.Threshold > 0 {
		rc.SnapshotThreshold = cfg.Snapshot.Threshold
	}
	if cfg.Snapshot.Interval > 0 {
		rc.SnapshotInterval = cfg.Snapshot.Interval
	}
	if cfg.Snapshot.TrailingLogs > 0 {
		rc.TrailingLogs = cfg.Snapshot.TrailingLogs
	}
	rc.LogOutput = io.Discard
	rc.Logger = newHCLogAdapter(logger)
	return rc
}
