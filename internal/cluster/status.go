package cluster

import (
	"github.com/hashicorp/raft"
)

type PeerInfo struct {
	NodeID      string
	RaftAddress string
	Voter       bool
	Reachable   bool
}

type Status struct {
	LeaderID          string
	LeaderRaftAddress string
	CurrentTerm       uint64
	CommitIndex       uint64
	Peers             []PeerInfo
	QuorumAvailable   bool
}

func (s *Service) Status() (*Status, error) {
	cfg, err := s.currentConfiguration()
	if err != nil {
		return nil, err
	}
	leaderAddr, leaderID := s.raftNode.LeaderWithID()
	peers := make([]PeerInfo, 0, len(cfg.Servers))
	for _, srv := range cfg.Servers {
		peers = append(peers, PeerInfo{
			NodeID:      string(srv.ID),
			RaftAddress: string(srv.Address),
			Voter:       srv.Suffrage == raft.Voter,
			Reachable:   s.peers.reachable(srv.ID),
		})
	}
	return &Status{
		LeaderID:          string(leaderID),
		LeaderRaftAddress: string(leaderAddr),
		CurrentTerm:       s.raftNode.CurrentTerm(),
		CommitIndex:       s.raftNode.CommitIndex(),
		Peers:             peers,
		QuorumAvailable:   leaderID != "",
	}, nil
}

func (s *Service) State() raft.RaftState {
	return s.raftNode.State()
}

func (s *Service) LeaderID() string {
	_, id := s.raftNode.LeaderWithID()
	return string(id)
}

func (s *Service) QuorumAvailable() bool {
	_, id := s.raftNode.LeaderWithID()
	return id != ""
}
