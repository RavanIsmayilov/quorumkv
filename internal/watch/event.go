package watch

type EventType uint8

const (
	EventUnspecified EventType = iota
	EventPut
	EventDelete
	EventExpire
	EventIncrement
	EventBatch
)

type Event struct {
	Namespace           string
	Key                 []byte
	Type                EventType
	Revision            uint64
	TransactionRevision uint64
	Value               []byte
	PreviousValue       []byte
	ExpireAtUnixNano    int64
}
