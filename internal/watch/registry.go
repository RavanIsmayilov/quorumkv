package watch

import (
	"sync"
	"sync/atomic"

	"quorumkv/internal/common"
)

type Filter struct {
	Namespace      string
	Key            []byte
	Prefix         []byte
	WholeNamespace bool
}

func (f Filter) matches(e Event) bool {
	if f.Namespace != "" && f.Namespace != e.Namespace {
		return false
	}
	if f.WholeNamespace {
		return true
	}
	if len(f.Key) > 0 {
		return string(f.Key) == string(e.Key)
	}
	if len(f.Prefix) > 0 {
		return common.HasPrefix(e.Key, f.Prefix)
	}
	return true
}

type Subscription struct {
	id       uint64
	filter   Filter
	ch       chan Event
	registry *Registry
	closed   atomic.Bool
}

func (s *Subscription) Events() <-chan Event {
	return s.ch
}

func (s *Subscription) Close() {
	if s.closed.CompareAndSwap(false, true) {
		s.registry.remove(s.id)
		close(s.ch)
	}
}

type Registry struct {
	mu             sync.Mutex
	subs           map[uint64]*Subscription
	nextID         uint64
	history        []Event
	retained       int
	bufferSize     int
	onSlowConsumer func()
	onPublish      func(EventType)
}

func NewRegistry(retained, bufferSize int) *Registry {
	return &Registry{
		subs:       make(map[uint64]*Subscription),
		retained:   retained,
		bufferSize: bufferSize,
	}
}

func (r *Registry) SetHooks(onSlowConsumer func(), onPublish func(EventType)) {
	r.onSlowConsumer = onSlowConsumer
	r.onPublish = onPublish
}

func (r *Registry) OldestRetainedRevision() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.history) == 0 {
		return 0
	}
	return r.history[0].Revision
}

func (r *Registry) Publish(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.history = append(r.history, e)
	if len(r.history) > r.retained {
		r.history = r.history[len(r.history)-r.retained:]
	}
	if r.onPublish != nil {
		r.onPublish(e.Type)
	}
	for id, sub := range r.subs {
		if !sub.filter.matches(e) {
			continue
		}
		select {
		case sub.ch <- e:
		default:
			delete(r.subs, id)
			if r.onSlowConsumer != nil {
				r.onSlowConsumer()
			}
			sub.closed.Store(true)
			close(sub.ch)
		}
	}
}

func (r *Registry) Subscribe(filter Filter, startRevision uint64) (*Subscription, []Event, uint64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var compactedAt uint64
	var compacted bool
	if startRevision > 0 && len(r.history) > 0 && startRevision < r.history[0].Revision {
		compactedAt = r.history[0].Revision
		compacted = true
	}
	var replay []Event
	if startRevision > 0 && !compacted {
		for _, e := range r.history {
			if e.Revision > startRevision && filter.matches(e) {
				replay = append(replay, e)
			}
		}
	}
	r.nextID++
	id := r.nextID
	sub := &Subscription{id: id, filter: filter, ch: make(chan Event, r.bufferSize), registry: r}
	r.subs[id] = sub
	return sub, replay, compactedAt, compacted
}

func (r *Registry) remove(id uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.subs, id)
}

func (r *Registry) ClientCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.subs)
}

func (r *Registry) CloseAll() {
	r.mu.Lock()
	subs := make([]*Subscription, 0, len(r.subs))
	for _, s := range r.subs {
		subs = append(subs, s)
	}
	r.mu.Unlock()
	for _, s := range subs {
		s.Close()
	}
}
