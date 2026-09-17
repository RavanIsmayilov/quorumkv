package cluster

import (
	"github.com/hashicorp/raft"
)

type PeerInfo struct {
	NodeID      string
	RaftAddress string
	Voter       bool
	State       string
	NextIndex   uint64
	MatchIndex  uint64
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
	stats := s.raftNode.Stats()
	leaderAddr, leaderID := s.raftNode.LeaderWithID()
	peers := make([]PeerInfo, 0, len(cfg.Servers))
	for _, srv := range cfg.Servers {
		peers = append(peers, PeerInfo{
			NodeID:      string(srv.ID),
			RaftAddress: string(srv.Address),
			Voter:       srv.Suffrage == raft.Voter,
			Reachable:   true,
		})
	}
	return &Status{
		LeaderID:          string(leaderID),
		LeaderRaftAddress: string(leaderAddr),
		CurrentTerm:       parseUint(stats["term"]),
		CommitIndex:       parseUint(stats["commit_index"]),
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

func parseUint(s string) uint64 {
	var v uint64
	for _, c := range s {
		if c < '0' || c > '9' {
			return v
		}
		v = v*10 + uint64(c-'0')
	}
	return v
}
