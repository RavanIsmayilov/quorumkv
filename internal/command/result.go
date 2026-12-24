package command

type RecordMeta struct {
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

type Result struct {
	Err                 error `json:"-"`
	Metadata            RecordMeta
	Previous            RecordMeta
	PreviousValue       []byte
	Value               []byte
	Results             []RecordMeta
	TransactionRevision uint64
	CasSucceeded        bool
	NewRevision         uint64
	IncrementValue      int64
	HasTTL              bool
	RemainingSeconds    int64
	IdempotentReplay    bool
}
