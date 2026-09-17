package pb

type RequestMeta struct {
	RequestID         string `json:"request_id,omitempty"`
	IdempotencyKey    string `json:"idempotency_key,omitempty"`
	DeadlineUnixNano  int64  `json:"deadline_unix_nano,omitempty"`
}

type RecordMetadata struct {
	Namespace        string `json:"namespace"`
	Key              []byte `json:"key"`
	Revision         uint64 `json:"revision"`
	CreateRevision   uint64 `json:"create_revision"`
	ModRevision      uint64 `json:"mod_revision"`
	ExpireAtUnixNano int64  `json:"expire_at_unix_nano,omitempty"`
	ContentType      string `json:"content_type,omitempty"`
	Tombstone        bool   `json:"tombstone,omitempty"`
	Exists           bool   `json:"exists"`
}

type LeaderHint struct {
	NotLeader           bool   `json:"not_leader,omitempty"`
	LeaderID            string `json:"leader_id,omitempty"`
	LeaderClientAddress string `json:"leader_client_address,omitempty"`
}

type ConsistencyMode int32

const (
	ConsistencyUnspecified ConsistencyMode = iota
	ConsistencyLinearizable
	ConsistencyStale
	ConsistencyBoundedStaleness
)

type ReadStatus struct {
	Consistency      ConsistencyMode `json:"consistency"`
	Stale            bool            `json:"stale"`
	AppliedIndex     uint64          `json:"applied_index"`
	ObservedRevision uint64          `json:"observed_revision"`
}
