package cluster

import (
	"fmt"
	"sync"
	"time"

	"github.com/hashicorp/raft"

	"quorumkv/internal/common"
)

type Service struct {
	raftNode     *raft.Raft
	peers        *peerTracker
	mu           sync.Mutex
	applyTimeout time.Duration
}

func NewService(raftNode *raft.Raft, applyTimeout time.Duration) *Service {
	return &Service{raftNode: raftNode, peers: newPeerTracker(), applyTimeout: applyTimeout}
}

func (s *Service) lock() func() {
	s.mu.Lock()
	return s.mu.Unlock
}

func (s *Service) currentConfiguration() (raft.Configuration, error) {
	future := s.raftNode.GetConfiguration()
	if err := future.Error(); err != nil {
		return raft.Configuration{}, fmt.Errorf("cluster: get configuration: %w", err)
	}
	return future.Configuration(), nil
}

func voterCount(cfg raft.Configuration) int {
	count := 0
	for _, srv := range cfg.Servers {
		if srv.Suffrage == raft.Voter {
			count++
		}
	}
	return count
}

func (s *Service) requireLeader() error {
	if s.raftNode.State() != raft.Leader {
		return common.ErrNotLeader
	}
	return nil
}

func (s *Service) AddNode(nodeID, raftAddress string, voter bool) (uint64, error) {
	defer s.lock()()
	if err := s.requireLeader(); err != nil {
		return 0, err
	}
	cfg, err := s.currentConfiguration()
	if err != nil {
		return 0, err
	}
	for _, srv := range cfg.Servers {
		if srv.ID == raft.ServerID(nodeID) {
			return 0, fmt.Errorf("%w: node id %s already a member", common.ErrAlreadyExists, nodeID)
		}
		if srv.Address == raft.ServerAddress(raftAddress) {
			return 0, fmt.Errorf("%w: raft address %s already in use", common.ErrAlreadyExists, raftAddress)
		}
	}
	var future raft.IndexFuture
	if voter {
		future = s.raftNode.AddVoter(raft.ServerID(nodeID), raft.ServerAddress(raftAddress), 0, s.applyTimeout)
	} else {
		future = s.raftNode.AddNonvoter(raft.ServerID(nodeID), raft.ServerAddress(raftAddress), 0, s.applyTimeout)
	}
	if err := future.Error(); err != nil {
		return 0, fmt.Errorf("cluster: add node: %w", err)
	}
	return future.Index(), nil
}

func (s *Service) PromoteNode(nodeID string) (uint64, error) {
	defer s.lock()()
	if err := s.requireLeader(); err != nil {
		return 0, err
	}
	cfg, err := s.currentConfiguration()
	if err != nil {
		return 0, err
	}
	var address raft.ServerAddress
	for _, srv := range cfg.Servers {
		if srv.ID == raft.ServerID(nodeID) {
			address = srv.Address
			if srv.Suffrage == raft.Voter {
				return 0, fmt.Errorf("%w: node %s is already a voter", common.ErrInvalidArgument, nodeID)
			}
		}
	}
	if address == "" {
		return 0, fmt.Errorf("%w: node %s not found", common.ErrNotFound, nodeID)
	}
	future := s.raftNode.AddVoter(raft.ServerID(nodeID), address, 0, s.applyTimeout)
	if err := future.Error(); err != nil {
		return 0, fmt.Errorf("cluster: promote node: %w", err)
	}
	return future.Index(), nil
}

func (s *Service) DemoteNode(nodeID string, confirmed bool) (uint64, error) {
	defer s.lock()()
	if err := s.requireLeader(); err != nil {
		return 0, err
	}
	cfg, err := s.currentConfiguration()
	if err != nil {
		return 0, err
	}
	if err := validateVoterRemoval(cfg, nodeID, confirmed); err != nil {
		return 0, err
	}
	future := s.raftNode.DemoteVoter(raft.ServerID(nodeID), 0, s.applyTimeout)
	if err := future.Error(); err != nil {
		return 0, fmt.Errorf("cluster: demote node: %w", err)
	}
	return future.Index(), nil
}

func (s *Service) RemoveNode(nodeID string, confirmed bool) (uint64, error) {
	defer s.lock()()
	if err := s.requireLeader(); err != nil {
		return 0, err
	}
	cfg, err := s.currentConfiguration()
	if err != nil {
		return 0, err
	}
	var target *raft.Server
	for i := range cfg.Servers {
		if cfg.Servers[i].ID == raft.ServerID(nodeID) {
			target = &cfg.Servers[i]
			break
		}
	}
	if target == nil {
		return 0, fmt.Errorf("%w: node %s not found", common.ErrNotFound, nodeID)
	}
	if target.Suffrage == raft.Voter {
		if err := validateVoterRemoval(cfg, nodeID, confirmed); err != nil {
			return 0, err
		}
	}
	future := s.raftNode.RemoveServer(raft.ServerID(nodeID), 0, s.applyTimeout)
	if err := future.Error(); err != nil {
		return 0, fmt.Errorf("cluster: remove node: %w", err)
	}
	return future.Index(), nil
}

func validateVoterRemoval(cfg raft.Configuration, nodeID string, confirmed bool) error {
	voters := voterCount(cfg)
	if voters <= 1 {
		return common.ErrLastVoter
	}
	if voters == 2 {
		if !confirmed {
			return fmt.Errorf("%w: removing this voter would leave a single-voter cluster with no fault tolerance, pass confirm=true to proceed", common.ErrUnsafeMembership)
		}
	}
	if !confirmed {
		return fmt.Errorf("%w: destructive membership operation requires explicit confirmation", common.ErrInvalidArgument)
	}
	return nil
}

func (s *Service) TransferLeadership(targetNodeID string) (string, error) {
	if err := s.requireLeader(); err != nil {
		return "", err
	}
	var future raft.Future
	if targetNodeID == "" {
		future = s.raftNode.LeadershipTransfer()
	} else {
		cfg, err := s.currentConfiguration()
		if err != nil {
			return "", err
		}
		var addr raft.ServerAddress
		found := false
		for _, srv := range cfg.Servers {
			if srv.ID == raft.ServerID(targetNodeID) {
				addr = srv.Address
				found = true
			}
		}
		if !found {
			return "", fmt.Errorf("%w: target node %s not found", common.ErrNotFound, targetNodeID)
		}
		future = s.raftNode.LeadershipTransferToServer(raft.ServerID(targetNodeID), addr)
	}
	if err := future.Error(); err != nil {
		return "", fmt.Errorf("cluster: transfer leadership: %w", err)
	}
	return s.LeaderID(), nil
}
