package node

import (
	"context"
	"time"

	"github.com/hashicorp/raft"
	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/metrics"
	"quorumkv/internal/namespace"
	"quorumkv/internal/storage"
)

const telemetryInterval = time.Second

func (n *Node) reportTelemetry(ctx context.Context) {
	ticker := time.NewTicker(telemetryInterval)
	defer ticker.Stop()
	for {
		n.publishTelemetry()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (n *Node) publishTelemetry() {
	n.metrics.SetRaft(metrics.RaftSnapshot{
		State:        int(n.raftNode.State()),
		Term:         n.raftNode.CurrentTerm(),
		CommitIndex:  n.raftNode.CommitIndex(),
		AppliedIndex: n.raftNode.AppliedIndex(),
	})
	n.metrics.SetPeers(n.peerReachability())
	for _, info := range n.namespaces() {
		n.metrics.SetKeyCount(info.Name, info.KeyCount)
		n.metrics.SetStoredBytes(info.Name, info.StoredBytes)
	}
}

func (n *Node) peerReachability() map[string]bool {
	if n.raftNode.State() != raft.Leader {
		return nil
	}
	status, err := n.clusterService.Status()
	if err != nil {
		return nil
	}
	peers := make(map[string]bool, len(status.Peers))
	for _, peer := range status.Peers {
		if peer.NodeID != n.cfg.NodeID {
			peers[peer.NodeID] = peer.Reachable
		}
	}
	return peers
}

func (n *Node) namespaces() []*namespace.Info {
	var infos []*namespace.Info
	_ = n.db.View(func(tx *bolt.Tx) (err error) {
		infos, err = namespace.List(tx)
		return err
	})
	return infos
}

func (n *Node) Revision() uint64 {
	var revision uint64
	_ = n.db.View(func(tx *bolt.Tx) error {
		revision = storage.CurrentRevision(tx)
		return nil
	})
	return revision
}
