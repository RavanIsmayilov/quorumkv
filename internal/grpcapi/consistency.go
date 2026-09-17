package grpcapi

import (
	"fmt"
	"time"

	"github.com/hashicorp/raft"

	"quorumkv/internal/common"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
)

func leaderHint(n *node.Node) *pb.LeaderHint {
	if n.Raft().State() == raft.Leader {
		return nil
	}
	return &pb.LeaderHint{NotLeader: true, LeaderID: n.Cluster().LeaderID()}
}

func ensureLinearizable(n *node.Node, timeout time.Duration) (*pb.LeaderHint, error) {
	if n.Raft().State() != raft.Leader {
		return leaderHint(n), common.ErrNotLeader
	}
	if !n.Cluster().QuorumAvailable() {
		return nil, common.ErrQuorumUnavailable
	}
	barrier := n.Raft().Barrier(timeout)
	if err := barrier.Error(); err != nil {
		return nil, fmt.Errorf("%w: %v", common.ErrUnavailable, err)
	}
	return nil, nil
}

func ensureBoundedStaleness(n *node.Node, limit time.Duration) error {
	if n.Raft().State() == raft.Leader {
		return nil
	}
	last := n.Raft().LastContact()
	if last.IsZero() {
		return common.ErrStalenessBound
	}
	if time.Since(last) > limit {
		return common.ErrStalenessBound
	}
	return nil
}

func resolveConsistency(n *node.Node, mode pb.ConsistencyMode, boundedLimit time.Duration, applyTimeout time.Duration) (*pb.ReadStatus, *pb.LeaderHint, error) {
	switch mode {
	case pb.ConsistencyStale:
		return &pb.ReadStatus{Consistency: pb.ConsistencyStale, Stale: true, AppliedIndex: n.FSM().AppliedIndex()}, nil, nil
	case pb.ConsistencyBoundedStaleness:
		if err := ensureBoundedStaleness(n, boundedLimit); err != nil {
			return nil, nil, err
		}
		return &pb.ReadStatus{Consistency: pb.ConsistencyBoundedStaleness, Stale: n.Raft().State() != raft.Leader, AppliedIndex: n.FSM().AppliedIndex()}, nil, nil
	default:
		hint, err := ensureLinearizable(n, applyTimeout)
		if err != nil {
			return nil, hint, err
		}
		return &pb.ReadStatus{Consistency: pb.ConsistencyLinearizable, AppliedIndex: n.FSM().AppliedIndex()}, nil, nil
	}
}
