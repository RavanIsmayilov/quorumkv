package pb

type CasCondition int32

const (
	CasUnspecified CasCondition = iota
	CasNotExists
	CasValueHash
	CasModRevision
	CasValueEquals
)

type PutRequest struct {
	Meta           *RequestMeta `json:"meta,omitempty"`
	Namespace      string       `json:"namespace"`
	Key            []byte       `json:"key"`
	Value          []byte       `json:"value"`
	ContentType    string       `json:"content_type,omitempty"`
	TTLSeconds     int64        `json:"ttl_seconds,omitempty"`
	ReturnPrevious bool         `json:"return_previous,omitempty"`
}

type PutResponse struct {
	Metadata   *RecordMetadata `json:"metadata,omitempty"`
	Previous   *RecordMetadata `json:"previous,omitempty"`
	LeaderHint *LeaderHint     `json:"leader_hint,omitempty"`
}

type GetRequest struct {
	Meta            *RequestMeta    `json:"meta,omitempty"`
	Namespace       string          `json:"namespace"`
	Key             []byte          `json:"key"`
	Consistency     ConsistencyMode `json:"consistency,omitempty"`
	MaxStalenessMs  uint32          `json:"max_staleness_ms,omitempty"`
}

type GetResponse struct {
	Found      bool            `json:"found"`
	Value      []byte          `json:"value,omitempty"`
	Metadata   *RecordMetadata `json:"metadata,omitempty"`
	Status     *ReadStatus     `json:"status,omitempty"`
	LeaderHint *LeaderHint     `json:"leader_hint,omitempty"`
}

type DeleteRequest struct {
	Meta           *RequestMeta `json:"meta,omitempty"`
	Namespace      string       `json:"namespace"`
	Key            []byte       `json:"key"`
	ReturnPrevious bool         `json:"return_previous,omitempty"`
}

type DeleteResponse struct {
	Existed    bool            `json:"existed"`
	Previous   *RecordMetadata `json:"previous,omitempty"`
	LeaderHint *LeaderHint     `json:"leader_hint,omitempty"`
}

type ExistsRequest struct {
	Meta        *RequestMeta    `json:"meta,omitempty"`
	Namespace   string          `json:"namespace"`
	Key         []byte          `json:"key"`
	Consistency ConsistencyMode `json:"consistency,omitempty"`
}

type ExistsResponse struct {
	Exists bool        `json:"exists"`
	Status *ReadStatus `json:"status,omitempty"`
}

type ListRequest struct {
	Meta        *RequestMeta    `json:"meta,omitempty"`
	Namespace   string          `json:"namespace"`
	Prefix      []byte          `json:"prefix,omitempty"`
	Limit       int32           `json:"limit,omitempty"`
	StartAfter  []byte          `json:"start_after,omitempty"`
	Consistency ConsistencyMode `json:"consistency,omitempty"`
}

type ListResponse struct {
	Items     []*RecordMetadata `json:"items,omitempty"`
	Values    [][]byte          `json:"values,omitempty"`
	Truncated bool              `json:"truncated"`
	Status    *ReadStatus       `json:"status,omitempty"`
}

type BatchGetRequest struct {
	Meta        *RequestMeta    `json:"meta,omitempty"`
	Namespace   string          `json:"namespace"`
	Keys        [][]byte        `json:"keys"`
	Consistency ConsistencyMode `json:"consistency,omitempty"`
}

type BatchGetResponse struct {
	Items  []*GetResponse `json:"items,omitempty"`
	Status *ReadStatus    `json:"status,omitempty"`
}

type MutationOpType int32

const (
	MutationUnspecified MutationOpType = iota
	MutationPut
	MutationDelete
)

type MutationOp struct {
	Type        MutationOpType `json:"type"`
	Key         []byte         `json:"key"`
	Value       []byte         `json:"value,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	TTLSeconds  int64          `json:"ttl_seconds,omitempty"`
}

type BatchMutateRequest struct {
	Meta      *RequestMeta  `json:"meta,omitempty"`
	Namespace string        `json:"namespace"`
	Ops       []*MutationOp `json:"ops"`
}

type BatchMutateResponse struct {
	Results             []*RecordMetadata `json:"results,omitempty"`
	TransactionRevision uint64            `json:"transaction_revision"`
	LeaderHint          *LeaderHint       `json:"leader_hint,omitempty"`
}

type CompareAndSwapRequest struct {
	Meta                *RequestMeta `json:"meta,omitempty"`
	Namespace           string       `json:"namespace"`
	Key                 []byte       `json:"key"`
	Condition           CasCondition `json:"condition"`
	ExpectedValue       []byte       `json:"expected_value,omitempty"`
	ExpectedValueHash   string       `json:"expected_value_hash,omitempty"`
	ExpectedModRevision uint64       `json:"expected_mod_revision,omitempty"`
	NewValue            []byte       `json:"new_value"`
	ContentType         string       `json:"content_type,omitempty"`
	TTLSeconds          int64        `json:"ttl_seconds,omitempty"`
}

type CompareAndSwapResponse struct {
	Succeeded   bool            `json:"succeeded"`
	Current     *RecordMetadata `json:"current,omitempty"`
	NewRevision uint64          `json:"new_revision,omitempty"`
	LeaderHint  *LeaderHint     `json:"leader_hint,omitempty"`
}

type CompareAndDeleteRequest struct {
	Meta                *RequestMeta `json:"meta,omitempty"`
	Namespace           string       `json:"namespace"`
	Key                 []byte       `json:"key"`
	Condition           CasCondition `json:"condition"`
	ExpectedValue       []byte       `json:"expected_value,omitempty"`
	ExpectedValueHash   string       `json:"expected_value_hash,omitempty"`
	ExpectedModRevision uint64       `json:"expected_mod_revision,omitempty"`
}

type CompareAndDeleteResponse struct {
	Succeeded  bool            `json:"succeeded"`
	Current    *RecordMetadata `json:"current,omitempty"`
	LeaderHint *LeaderHint     `json:"leader_hint,omitempty"`
}

type IncrementRequest struct {
	Meta       *RequestMeta `json:"meta,omitempty"`
	Namespace  string       `json:"namespace"`
	Key        []byte       `json:"key"`
	Delta      int64        `json:"delta"`
	TTLSeconds int64        `json:"ttl_seconds,omitempty"`
}

type IncrementResponse struct {
	Value      int64           `json:"value"`
	Metadata   *RecordMetadata `json:"metadata,omitempty"`
	LeaderHint *LeaderHint     `json:"leader_hint,omitempty"`
}

type TTLOperation int32

const (
	TTLOpUnspecified TTLOperation = iota
	TTLOpSet
	TTLOpUpdate
	TTLOpRemove
	TTLOpGet
)

type TtlRequest struct {
	Meta       *RequestMeta `json:"meta,omitempty"`
	Namespace  string       `json:"namespace"`
	Key        []byte       `json:"key"`
	Operation  TTLOperation `json:"operation"`
	TTLSeconds int64        `json:"ttl_seconds,omitempty"`
}

type TtlResponse struct {
	HasTTL           bool            `json:"has_ttl"`
	RemainingSeconds int64           `json:"remaining_seconds,omitempty"`
	Metadata         *RecordMetadata `json:"metadata,omitempty"`
	LeaderHint       *LeaderHint     `json:"leader_hint,omitempty"`
}

type WatchEventType int32

const (
	WatchEventUnspecified WatchEventType = iota
	WatchEventPut
	WatchEventDelete
	WatchEventExpire
	WatchEventIncrement
	WatchEventBatch
)

type WatchRequest struct {
	Meta              *RequestMeta `json:"meta,omitempty"`
	Namespace         string       `json:"namespace"`
	Key               []byte       `json:"key,omitempty"`
	Prefix            []byte       `json:"prefix,omitempty"`
	WholeNamespace    bool         `json:"whole_namespace,omitempty"`
	StartRevision     uint64       `json:"start_revision,omitempty"`
	WithValues        bool         `json:"with_values,omitempty"`
	WithPreviousValue bool         `json:"with_previous_value,omitempty"`
}

type WatchEvent struct {
	Namespace           string         `json:"namespace"`
	Key                 []byte         `json:"key"`
	Type                WatchEventType `json:"type"`
	Revision            uint64         `json:"revision"`
	TransactionRevision uint64         `json:"transaction_revision"`
	Value               []byte         `json:"value,omitempty"`
	PreviousValue       []byte         `json:"previous_value,omitempty"`
	ExpireAtUnixNano    int64          `json:"expire_at_unix_nano,omitempty"`
}

type WatchResponse struct {
	Event             *WatchEvent `json:"event,omitempty"`
	CompactedRevision uint64      `json:"compacted_revision,omitempty"`
	Bookmark          bool        `json:"bookmark,omitempty"`
}
