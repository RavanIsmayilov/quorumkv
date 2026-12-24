package console

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

const (
	pollInterval = 250 * time.Millisecond
	pollTimeout  = 800 * time.Millisecond
	shownEntries = 12
)

type Member struct {
	ID            string
	ClientAddress string
	AdminAddress  string
}

type Controller interface {
	Stop(nodeID string) error
	Start(nodeID string) error
}

type Monitor struct {
	members []Member
	admin   *client.Client
	control Controller
	writer  *Writer
	feed    *Feed
	logger  *slog.Logger

	mu      sync.Mutex
	tracker *tracker
}

func NewMonitor(members []Member, admin *client.Client, writer *Writer, control Controller, logger *slog.Logger) *Monitor {
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.ID)
	}
	return &Monitor{
		members: members, admin: admin, control: control, writer: writer,
		feed: NewFeed(), logger: logger, tracker: newTracker(ids),
	}
}

func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		m.poll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Monitor) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state()
}

func (m *Monitor) StopNode(nodeID string) error {
	stoppedAt := time.Now()
	if err := m.control.Stop(nodeID); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tracker.markStopped(stoppedAt, nodeID)
	m.publish()
	return nil
}

func (m *Monitor) Member(nodeID string) (Member, bool) {
	index := slices.IndexFunc(m.members, func(member Member) bool { return member.ID == nodeID })
	if index < 0 {
		return Member{}, false
	}
	return m.members[index], true
}

func (m *Monitor) RunningMembers() []Member {
	state := m.State()
	running := make([]Member, 0, len(m.members))
	for i, node := range state.Nodes {
		switch {
		case node.Status != StatusRunning:
		case node.ID == state.LeaderID:
			running = slices.Insert(running, 0, m.members[i])
		default:
			running = append(running, m.members[i])
		}
	}
	return running
}

func (m *Monitor) state() State {
	state := m.tracker.snapshot()
	state.CanControlNodes = m.control != nil
	if m.writer != nil {
		writer := m.writer.State()
		state.Writer = &writer
	}
	return state
}

func (m *Monitor) publish() {
	message, err := json.Marshal(m.state())
	if err != nil {
		m.logger.Error("encode cluster state", "error", err)
		return
	}
	m.feed.Publish(message)
}

func (m *Monitor) poll(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	observations := make([]observation, len(m.members))
	var group sync.WaitGroup
	for i, member := range m.members {
		group.Go(func() { observations[i] = m.ask(ctx, member) })
	}
	group.Wait()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tracker.observe(time.Now(), observations)
	m.publish()
}

func (m *Monitor) ask(ctx context.Context, member Member) observation {
	seen := observation{nodeID: member.ID, startedAt: time.Now()}
	service, err := m.admin.Cluster(member.AdminAddress)
	if err != nil {
		return seen
	}
	ctx = m.admin.Authorize(ctx)
	status, err := service.NodeStatus(ctx, &pb.NodeStatusRequest{})
	if err != nil {
		return seen
	}
	tail, err := service.LogTail(ctx, &pb.LogTailRequest{Limit: shownEntries})
	if err != nil {
		return seen
	}
	seen.answered = true
	seen.role = Role(strings.ToLower(status.RaftState))
	seen.term, seen.lastIndex, seen.commit = status.CurrentTerm, status.LastIndex, status.CommitIndex
	seen.log = toLogEntries(tail.Entries)
	if seen.role == RoleLeader {
		seen.membership = askMembership(ctx, service)
	}
	return seen
}

func askMembership(ctx context.Context, service pb.ClusterServiceClient) *membership {
	status, err := service.ClusterStatus(ctx, &pb.ClusterStatusRequest{})
	if err != nil {
		return nil
	}
	members := &membership{clusterID: status.ClusterID, voters: make(map[string]bool, len(status.Peers))}
	for _, peer := range status.Peers {
		members.voters[peer.NodeID] = peer.Voter
	}
	return members
}

func toLogEntries(entries []*pb.LogEntry) []LogEntry {
	log := make([]LogEntry, 0, len(entries))
	for _, entry := range entries {
		log = append(log, LogEntry{Index: entry.Index, Term: entry.Term, Kind: entry.Kind})
	}
	return log
}
