package console

import (
	"bytes"
	"sync"
)

type Feed struct {
	mu          sync.Mutex
	latest      []byte
	subscribers map[chan []byte]struct{}
}

func NewFeed() *Feed {
	return &Feed{subscribers: make(map[chan []byte]struct{})}
}

func (f *Feed) Publish(message []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if bytes.Equal(message, f.latest) {
		return
	}
	f.latest = message
	for subscriber := range f.subscribers {
		replace(subscriber, message)
	}
}

func (f *Feed) Subscribe() (<-chan []byte, func()) {
	subscriber := make(chan []byte, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.latest != nil {
		subscriber <- f.latest
	}
	f.subscribers[subscriber] = struct{}{}
	return subscriber, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.subscribers, subscriber)
	}
}

func replace(subscriber chan []byte, message []byte) {
	select {
	case <-subscriber:
	default:
	}
	subscriber <- message
}
