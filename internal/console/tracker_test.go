package console

import (
	"testing"
	"time"
)

type simulation struct {
	t       *testing.T
	tracker *tracker
	now     time.Time
}

func newSimulation(t *testing.T) *simulation {
	return &simulation{t: t, tracker: newTracker([]string{"node1", "node2", "node3"}), now: time.Unix(1_000, 0)}
}

func (s *simulation) poll(after time.Duration, observations ...observation) State {
	s.now = s.now.Add(after)
	for i := range observations {
		if observations[i].startedAt.IsZero() {
			observations[i].startedAt = s.now
		}
	}
	s.tracker.observe(s.now, observations)
	return s.tracker.snapshot()
}

func answers(id string, role Role, term, index uint64) observation {
	return observation{nodeID: id, answered: true, role: role, term: term, lastIndex: index, commit: index}
}

func silent(id string) observation { return observation{nodeID: id} }

func (s *simulation) healthy() State {
	return s.poll(time.Second, answers("node1", RoleLeader, 2, 10), answers("node2", RoleFollower, 2, 10), answers("node3", RoleFollower, 2, 10))
}

func (s *simulation) expectEvents(want ...EventKind) {
	s.t.Helper()
	if len(s.tracker.events) != len(want) {
		s.t.Fatalf("events = %+v, want %v", s.tracker.events, want)
	}
	for i, event := range s.tracker.events {
		if event.Kind != want[i] {
			s.t.Fatalf("event %d = %s, want %s", i, event.Kind, want[i])
		}
	}
}

func TestStoppedLeaderIsReplaced(t *testing.T) {
	s := newSimulation(t)
	s.healthy()
	s.tracker.markStopped(s.now, "node1")
	state := s.poll(1500*time.Millisecond, silent("node1"), answers("node2", RoleCandidate, 3, 10), answers("node3", RoleFollower, 3, 10))
	if state.LeaderID != "" || state.Failover != nil {
		t.Fatalf("leader = %q during the vote", state.LeaderID)
	}
	state = s.poll(500*time.Millisecond, silent("node1"), answers("node2", RoleLeader, 3, 11), answers("node3", RoleFollower, 3, 11))
	if state.LeaderID != "node2" || state.Failover == nil || state.Failover.Millis != 2000 || state.Failover.From != "node1" {
		t.Fatalf("leader = %q, failover = %+v", state.LeaderID, state.Failover)
	}
	s.expectEvents(EventElected, EventLeaderless, EventStopped, EventElected)
}

func TestReturnedNodeReportsWhatItMissed(t *testing.T) {
	s := newSimulation(t)
	s.healthy()
	s.tracker.markStopped(s.now, "node3")
	s.poll(time.Second, answers("node1", RoleLeader, 2, 17), answers("node2", RoleFollower, 2, 17), silent("node3"))
	s.poll(time.Second, answers("node1", RoleLeader, 2, 17), answers("node2", RoleFollower, 2, 17), answers("node3", RoleFollower, 2, 10))
	s.expectEvents(EventReturned, EventStopped, EventElected)
	s.poll(time.Second, answers("node1", RoleLeader, 2, 18), answers("node2", RoleFollower, 2, 18), answers("node3", RoleFollower, 2, 18))
	s.expectEvents(EventCaughtUp, EventReturned, EventStopped, EventElected)
	if got := s.tracker.events[0].Count; got != 7 {
		t.Fatalf("missed changes = %d, want 7", got)
	}
}

func TestOneLostAnswerIsNotAnOutage(t *testing.T) {
	s := newSimulation(t)
	s.healthy()
	leader, follower := answers("node1", RoleLeader, 2, 10), answers("node2", RoleFollower, 2, 10)
	if state := s.poll(time.Second, leader, follower, silent("node3")); state.Nodes[2].Status != StatusRunning {
		t.Fatalf("status = %s after one lost answer", state.Nodes[2].Status)
	}
	if state := s.poll(time.Second, leader, follower, silent("node3")); state.Nodes[2].Status != StatusUnreachable {
		t.Fatalf("status = %s after two lost answers", state.Nodes[2].Status)
	}
}

func TestAnswerFromBeforeTheStopIsIgnored(t *testing.T) {
	s := newSimulation(t)
	s.healthy()
	late := answers("node3", RoleFollower, 2, 10)
	late.startedAt = s.now.Add(-time.Millisecond)
	s.tracker.markStopped(s.now, "node3")
	state := s.poll(time.Millisecond, answers("node1", RoleLeader, 2, 10), answers("node2", RoleFollower, 2, 10), late)
	if state.Nodes[2].Status != StatusStopped {
		t.Fatalf("status = %s, want stopped", state.Nodes[2].Status)
	}
}

func TestLearnersDoNotCountForTheMajority(t *testing.T) {
	s := newSimulation(t)
	leader := answers("node1", RoleLeader, 2, 10)
	leader.membership = &membership{clusterID: "test", voters: map[string]bool{"node1": true, "node2": true, "node3": false}}
	state := s.poll(time.Second, leader, answers("node2", RoleFollower, 2, 10), answers("node3", RoleFollower, 2, 10))
	if state.Voters != 2 || state.Majority != 2 || state.Nodes[2].Role != RoleLearner {
		t.Fatalf("voters = %d, majority = %d, node3 = %s", state.Voters, state.Majority, state.Nodes[2].Role)
	}
}
