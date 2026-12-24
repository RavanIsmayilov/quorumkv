package cluster

import (
	"sync"

	"github.com/hashicorp/raft"
)

type peerTracker struct {
	mu          sync.RWMutex
	unreachable map[raft.ServerID]struct{}
}

func newPeerTracker() *peerTracker {
	return &peerTracker{unreachable: make(map[raft.ServerID]struct{})}
}

func (t *peerTracker) mark(id raft.ServerID, reachable bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if reachable {
		delete(t.unreachable, id)
		return
	}
	t.unreachable[id] = struct{}{}
}

func (t *peerTracker) reachable(id raft.ServerID) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	_, down := t.unreachable[id]
	return !down
}

func (t *peerTracker) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	clear(t.unreachable)
}

func (s *Service) Observe(observation any) {
	switch event := observation.(type) {
	case raft.FailedHeartbeatObservation:
		s.peers.mark(event.PeerID, false)
	case raft.ResumedHeartbeatObservation:
		s.peers.mark(event.PeerID, true)
	case raft.LeaderObservation:
		s.peers.reset()
	}
}
