package console

import "time"

type NodeStatus string

const (
	StatusRunning     NodeStatus = "running"
	StatusStopped     NodeStatus = "stopped"
	StatusUnreachable NodeStatus = "unreachable"
)

type Role string

const (
	RoleLeader    Role = "leader"
	RoleFollower  Role = "follower"
	RoleCandidate Role = "candidate"
	RoleLearner   Role = "learner"
)

type EventKind string

const (
	EventStopped     EventKind = "stopped"
	EventUnreachable EventKind = "unreachable"
	EventReturned    EventKind = "returned"
	EventCaughtUp    EventKind = "caught_up"
	EventLeaderless  EventKind = "leaderless"
	EventElected     EventKind = "elected"
)

type State struct {
	ClusterID       string       `json:"clusterId"`
	LeaderID        string       `json:"leaderId"`
	Term            uint64       `json:"term"`
	CommitIndex     uint64       `json:"commitIndex"`
	Voters          int          `json:"voters"`
	Majority        int          `json:"majority"`
	Nodes           []NodeState  `json:"nodes"`
	Failover        *Failover    `json:"failover"`
	Events          []Event      `json:"events"`
	Writer          *WriterState `json:"writer"`
	CanControlNodes bool         `json:"canControlNodes"`
}

type NodeState struct {
	ID        string     `json:"id"`
	Status    NodeStatus `json:"status"`
	Role      Role       `json:"role"`
	LastIndex uint64     `json:"lastIndex"`
	Log       []LogEntry `json:"log"`
	DownSince *time.Time `json:"downSince"`
}

type LogEntry struct {
	Index uint64 `json:"index"`
	Term  uint64 `json:"term"`
	Kind  string `json:"kind"`
}

type Failover struct {
	From   string    `json:"from"`
	To     string    `json:"to"`
	Millis int64     `json:"millis"`
	At     time.Time `json:"at"`
}

type Event struct {
	ID     int       `json:"id"`
	At     time.Time `json:"at"`
	Kind   EventKind `json:"kind"`
	NodeID string    `json:"nodeId"`
	Term   uint64    `json:"term"`
	Count  uint64    `json:"count"`
}

type WriterState struct {
	Running       bool  `json:"running"`
	Waiting       bool  `json:"waiting"`
	Acknowledged  int64 `json:"acknowledged"`
	Lost          int64 `json:"lost"`
	LongestMillis int64 `json:"longestMillis"`
}
