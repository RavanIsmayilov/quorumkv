package pb

type PeerInfo struct {
	NodeID      string `json:"node_id"`
	RaftAddress string `json:"raft_address"`
	Voter       bool   `json:"voter"`
	Reachable   bool   `json:"reachable"`
}

type ClusterStatusRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type ClusterStatusResponse struct {
	ClusterID         string      `json:"cluster_id"`
	LeaderID          string      `json:"leader_id"`
	LeaderRaftAddress string      `json:"leader_raft_address"`
	CurrentTerm       uint64      `json:"current_term"`
	CommitIndex       uint64      `json:"commit_index"`
	Peers             []*PeerInfo `json:"peers,omitempty"`
	QuorumAvailable   bool        `json:"quorum_available"`
}

type NodeStatusRequest struct {
	Meta   *RequestMeta `json:"meta,omitempty"`
	NodeID string       `json:"node_id,omitempty"`
}

type NodeStatusResponse struct {
	NodeID             string `json:"node_id"`
	RaftState          string `json:"raft_state"`
	CurrentTerm        uint64 `json:"current_term"`
	Revision           uint64 `json:"revision"`
	AppliedIndex       uint64 `json:"applied_index"`
	LastIndex          uint64 `json:"last_index"`
	CommitIndex        uint64 `json:"commit_index"`
	StorageReady       bool   `json:"storage_ready"`
	ClientServiceReady bool   `json:"client_service_ready"`
	QuorumAvailable    bool   `json:"quorum_available"`
	LeaderAvailable    bool   `json:"leader_available"`
	LeaderID           string `json:"leader_id"`
}

type LogTailRequest struct {
	Meta  *RequestMeta `json:"meta,omitempty"`
	Limit uint32       `json:"limit,omitempty"`
}

type LogEntry struct {
	Index uint64 `json:"index"`
	Term  uint64 `json:"term"`
	Kind  string `json:"kind"`
}

type LogTailResponse struct {
	Entries []*LogEntry `json:"entries,omitempty"`
}

type AddNodeRequest struct {
	Meta        *RequestMeta `json:"meta,omitempty"`
	NodeID      string       `json:"node_id"`
	RaftAddress string       `json:"raft_address"`
	Voter       bool         `json:"voter"`
}

type AddNodeResponse struct {
	Applied     bool        `json:"applied"`
	ConfigIndex uint64      `json:"config_index"`
	LeaderHint  *LeaderHint `json:"leader_hint,omitempty"`
}

type PromoteNodeRequest struct {
	Meta   *RequestMeta `json:"meta,omitempty"`
	NodeID string       `json:"node_id"`
}

type PromoteNodeResponse struct {
	Applied     bool        `json:"applied"`
	ConfigIndex uint64      `json:"config_index"`
	LeaderHint  *LeaderHint `json:"leader_hint,omitempty"`
}

type DemoteNodeRequest struct {
	Meta    *RequestMeta `json:"meta,omitempty"`
	NodeID  string       `json:"node_id"`
	Confirm bool         `json:"confirm,omitempty"`
}

type DemoteNodeResponse struct {
	Applied     bool        `json:"applied"`
	ConfigIndex uint64      `json:"config_index"`
	LeaderHint  *LeaderHint `json:"leader_hint,omitempty"`
}

type RemoveNodeRequest struct {
	Meta    *RequestMeta `json:"meta,omitempty"`
	NodeID  string       `json:"node_id"`
	Confirm bool         `json:"confirm,omitempty"`
}

type RemoveNodeResponse struct {
	Applied     bool        `json:"applied"`
	ConfigIndex uint64      `json:"config_index"`
	LeaderHint  *LeaderHint `json:"leader_hint,omitempty"`
}

type TransferLeadershipRequest struct {
	Meta         *RequestMeta `json:"meta,omitempty"`
	TargetNodeID string       `json:"target_node_id,omitempty"`
}

type TransferLeadershipResponse struct {
	Transferred bool        `json:"transferred"`
	NewLeaderID string      `json:"new_leader_id,omitempty"`
	LeaderHint  *LeaderHint `json:"leader_hint,omitempty"`
}
