package console

import (
	"maps"
	"slices"
	"time"
)

const (
	missesUntilDown = 2
	keptEvents      = 50
)

type observation struct {
	nodeID     string
	startedAt  time.Time
	answered   bool
	role       Role
	term       uint64
	lastIndex  uint64
	commit     uint64
	log        []LogEntry
	membership *membership
}

type membership struct {
	clusterID string
	voters    map[string]bool
}

type trackedNode struct {
	state      NodeState
	term       uint64
	commit     uint64
	misses     int
	stoppedAt  time.Time
	catchUpTo  uint64
	catchUpGap uint64
}

type tracker struct {
	nodes      map[string]*trackedNode
	order      []string
	membership membership
	leaderID   string
	term       uint64
	commit     uint64
	lostLeader string
	lostAt     time.Time
	failover   *Failover
	events     []Event
	lastEvent  int
}

func newTracker(nodeIDs []string) *tracker {
	t := &tracker{nodes: make(map[string]*trackedNode, len(nodeIDs)), order: nodeIDs}
	for _, id := range nodeIDs {
		t.nodes[id] = &trackedNode{state: NodeState{ID: id, Status: StatusUnreachable, Log: []LogEntry{}}}
	}
	return t
}

func (t *tracker) observe(now time.Time, observations []observation) {
	for _, seen := range observations {
		node := t.nodes[seen.nodeID]
		if seen.answered {
			t.nodeAnswered(now, node, seen)
		} else {
			t.nodeMissed(now, node)
		}
	}
	t.updateLeader(now)
	t.reportCaughtUp(now)
}

func (t *tracker) markStopped(now time.Time, nodeID string) {
	node := t.nodes[nodeID]
	node.stoppedAt = now
	t.takeDown(now, node, StatusStopped)
	t.record(now, Event{Kind: EventStopped, NodeID: nodeID})
	t.updateLeader(now)
}

func (t *tracker) nodeAnswered(now time.Time, node *trackedNode, seen observation) {
	if seen.startedAt.Before(node.stoppedAt) {
		return
	}
	if node.state.DownSince != nil {
		node.catchUpTo = t.commit
		node.catchUpGap = t.commit - min(t.commit, node.state.LastIndex)
		t.record(now, Event{Kind: EventReturned, NodeID: node.state.ID})
	}
	node.misses = 0
	node.term, node.commit = seen.term, seen.commit
	node.state.Status, node.state.DownSince = StatusRunning, nil
	node.state.Role, node.state.LastIndex, node.state.Log = seen.role, seen.lastIndex, seen.log
	if seen.membership != nil {
		t.membership = *seen.membership
	}
}

func (t *tracker) nodeMissed(now time.Time, node *trackedNode) {
	node.misses++
	if node.state.Status != StatusRunning || node.misses < missesUntilDown {
		return
	}
	t.takeDown(now, node, StatusUnreachable)
	t.record(now, Event{Kind: EventUnreachable, NodeID: node.state.ID})
}

func (t *tracker) takeDown(now time.Time, node *trackedNode, status NodeStatus) {
	node.state.Status, node.state.Role, node.state.DownSince = status, "", &now
	node.catchUpTo = 0
}

func (t *tracker) updateLeader(now time.Time) {
	leader := t.findLeader()
	if leader == nil {
		t.loseLeader(now)
		return
	}
	t.commit = max(t.commit, leader.commit)
	if leader.state.ID == t.leaderID && leader.term == t.term {
		return
	}
	t.leaderID, t.term = leader.state.ID, leader.term
	t.record(now, Event{Kind: EventElected, NodeID: t.leaderID, Term: t.term})
	if t.lostLeader != "" && t.lostLeader != t.leaderID {
		t.failover = &Failover{From: t.lostLeader, To: t.leaderID, Millis: now.Sub(t.lostAt).Milliseconds(), At: now}
	}
	t.lostLeader = ""
}

func (t *tracker) loseLeader(now time.Time) {
	if t.leaderID == "" {
		return
	}
	t.lostLeader, t.lostAt = t.leaderID, now
	t.leaderID = ""
	t.record(now, Event{Kind: EventLeaderless, NodeID: t.lostLeader, Term: t.term})
}

func (t *tracker) findLeader() *trackedNode {
	var leader *trackedNode
	for _, id := range t.order {
		node := t.nodes[id]
		if node.state.Status != StatusRunning || node.state.Role != RoleLeader {
			continue
		}
		if leader == nil || node.term > leader.term {
			leader = node
		}
	}
	return leader
}

func (t *tracker) reportCaughtUp(now time.Time) {
	for _, id := range t.order {
		node := t.nodes[id]
		if node.catchUpTo == 0 || node.state.LastIndex < node.catchUpTo {
			continue
		}
		if node.catchUpGap > 0 {
			t.record(now, Event{Kind: EventCaughtUp, NodeID: id, Count: node.catchUpGap})
		}
		node.catchUpTo = 0
	}
}

func (t *tracker) record(now time.Time, event Event) {
	t.lastEvent++
	event.ID, event.At = t.lastEvent, now
	t.events = slices.Insert(t.events, 0, event)
	t.events = t.events[:min(len(t.events), keptEvents)]
}

func (t *tracker) snapshot() State {
	voters := len(t.order)
	if t.membership.voters != nil {
		voters = countVoters(t.membership.voters)
	}
	state := State{
		ClusterID: t.membership.clusterID, LeaderID: t.leaderID, Term: t.term, CommitIndex: t.commit,
		Voters: voters, Majority: voters/2 + 1,
		Nodes: make([]NodeState, 0, len(t.order)), Failover: t.failover, Events: append([]Event{}, t.events...),
	}
	for _, id := range t.order {
		node := t.nodes[id].state
		if node.Role == RoleFollower && t.isLearner(id) {
			node.Role = RoleLearner
		}
		state.Nodes = append(state.Nodes, node)
	}
	return state
}

func (t *tracker) isLearner(nodeID string) bool {
	voter, known := t.membership.voters[nodeID]
	return known && !voter
}

func countVoters(members map[string]bool) int {
	count := 0
	for voter := range maps.Values(members) {
		if voter {
			count++
		}
	}
	return count
}
