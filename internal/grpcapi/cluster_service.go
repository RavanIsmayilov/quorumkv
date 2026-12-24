package grpcapi

import (
	"context"

	"quorumkv/internal/auth"
	"quorumkv/internal/common"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
)

const (
	defaultLogTail = 20
	maxLogTail     = 100
)

type ClusterServer struct {
	node *node.Node
}

func NewClusterServer(n *node.Node) *ClusterServer {
	return &ClusterServer{node: n}
}

func requireIdentity(ctx context.Context, perm auth.Permission) (*auth.Identity, error) {
	identity := IdentityFromContext(ctx)
	if identity == nil {
		return nil, toStatus(common.ErrUnauthenticated)
	}
	if err := identity.Require(perm); err != nil {
		return nil, toStatus(err)
	}
	return identity, nil
}

func (s *ClusterServer) ClusterStatus(ctx context.Context, req *pb.ClusterStatusRequest) (*pb.ClusterStatusResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterInspect); err != nil {
		return nil, err
	}
	status, err := s.node.Cluster().Status()
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.ClusterStatusResponse{
		ClusterID: s.node.Config().ClusterID, LeaderID: status.LeaderID, LeaderRaftAddress: status.LeaderRaftAddress,
		CurrentTerm: status.CurrentTerm, CommitIndex: status.CommitIndex, QuorumAvailable: status.QuorumAvailable,
	}
	for _, p := range status.Peers {
		resp.Peers = append(resp.Peers, &pb.PeerInfo{
			NodeID: p.NodeID, RaftAddress: p.RaftAddress, Voter: p.Voter, Reachable: p.Reachable,
		})
	}
	return resp, nil
}

func (s *ClusterServer) NodeStatus(ctx context.Context, req *pb.NodeStatusRequest) (*pb.NodeStatusResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterInspect); err != nil {
		return nil, err
	}
	state := s.node.Raft().State()
	return &pb.NodeStatusResponse{
		NodeID: s.node.Config().NodeID, RaftState: state.String(),
		AppliedIndex: s.node.Raft().AppliedIndex(), CommitIndex: s.node.Raft().CommitIndex(),
		LastIndex: s.node.Raft().LastIndex(), CurrentTerm: s.node.Raft().CurrentTerm(), Revision: s.node.Revision(),
		StorageReady: true, ClientServiceReady: true,
		QuorumAvailable: s.node.Cluster().QuorumAvailable(), LeaderAvailable: s.node.Cluster().LeaderID() != "",
		LeaderID: s.node.Cluster().LeaderID(),
	}, nil
}

func (s *ClusterServer) LogTail(ctx context.Context, req *pb.LogTailRequest) (*pb.LogTailResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterInspect); err != nil {
		return nil, err
	}
	entries, err := s.node.RaftStore().Tail(logTailLimit(req.Limit))
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.LogTailResponse{Entries: make([]*pb.LogEntry, 0, len(entries))}
	for _, entry := range entries {
		resp.Entries = append(resp.Entries, &pb.LogEntry{Index: entry.Index, Term: entry.Term, Kind: entry.Kind})
	}
	return resp, nil
}

func logTailLimit(requested uint32) uint64 {
	if requested == 0 {
		return defaultLogTail
	}
	return uint64(min(requested, maxLogTail))
}

func (s *ClusterServer) AddNode(ctx context.Context, req *pb.AddNodeRequest) (*pb.AddNodeResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	idx, err := s.node.Cluster().AddNode(req.NodeID, req.RaftAddress, req.Voter)
	if err != nil {
		return &pb.AddNodeResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.AddNodeResponse{Applied: true, ConfigIndex: idx}, nil
}

func (s *ClusterServer) PromoteNode(ctx context.Context, req *pb.PromoteNodeRequest) (*pb.PromoteNodeResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	idx, err := s.node.Cluster().PromoteNode(req.NodeID)
	if err != nil {
		return &pb.PromoteNodeResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.PromoteNodeResponse{Applied: true, ConfigIndex: idx}, nil
}

func (s *ClusterServer) DemoteNode(ctx context.Context, req *pb.DemoteNodeRequest) (*pb.DemoteNodeResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	idx, err := s.node.Cluster().DemoteNode(req.NodeID, req.Confirm)
	if err != nil {
		return &pb.DemoteNodeResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.DemoteNodeResponse{Applied: true, ConfigIndex: idx}, nil
}

func (s *ClusterServer) RemoveNode(ctx context.Context, req *pb.RemoveNodeRequest) (*pb.RemoveNodeResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	idx, err := s.node.Cluster().RemoveNode(req.NodeID, req.Confirm)
	if err != nil {
		return &pb.RemoveNodeResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.RemoveNodeResponse{Applied: true, ConfigIndex: idx}, nil
}

func (s *ClusterServer) TransferLeadership(ctx context.Context, req *pb.TransferLeadershipRequest) (*pb.TransferLeadershipResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	newLeader, err := s.node.Cluster().TransferLeadership(req.TargetNodeID)
	if err != nil {
		return &pb.TransferLeadershipResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.TransferLeadershipResponse{Transferred: true, NewLeaderID: newLeader}, nil
}
