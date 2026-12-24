package pb

type SnapshotInfo struct {
	ID              string `json:"id"`
	LastIndex       uint64 `json:"last_index"`
	LastTerm        uint64 `json:"last_term"`
	GlobalRevision  uint64 `json:"global_revision"`
	CreatedUnixNano int64  `json:"created_unix_nano"`
	SizeBytes       int64  `json:"size_bytes"`
	ChecksumSHA256  string `json:"checksum_sha256"`
	SchemaVersion   uint32 `json:"schema_version"`
}

type CreateSnapshotRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type CreateSnapshotResponse struct {
	Info       *SnapshotInfo `json:"info,omitempty"`
	LeaderHint *LeaderHint   `json:"leader_hint,omitempty"`
}

type ListSnapshotsRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type ListSnapshotsResponse struct {
	Snapshots []*SnapshotInfo `json:"snapshots,omitempty"`
}

type VerifySnapshotRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
	ID   string       `json:"id"`
}

type VerifySnapshotResponse struct {
	Valid  bool   `json:"valid"`
	Detail string `json:"detail,omitempty"`
}

type SnapshotStatusRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type SnapshotStatusResponse struct {
	InProgress      bool          `json:"in_progress"`
	LastCompleted   *SnapshotInfo `json:"last_completed,omitempty"`
	Threshold       int64         `json:"threshold"`
	IntervalSeconds int64         `json:"interval_seconds"`
	RetentionCount  int32         `json:"retention_count"`
}
