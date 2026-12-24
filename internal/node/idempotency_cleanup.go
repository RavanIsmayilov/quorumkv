package node

import (
	"context"
	"sync"
	"time"

	"quorumkv/internal/command"
)

type idempotencyCleaner struct {
	node      *Node
	retention time.Duration
	interval  time.Duration
	mu        sync.Mutex
	cancel    context.CancelFunc
}

func newIdempotencyCleaner(n *Node, retention, interval time.Duration) *idempotencyCleaner {
	if interval <= 0 {
		interval = time.Minute
	}
	return &idempotencyCleaner{node: n, retention: retention, interval: interval}
}

func (c *idempotencyCleaner) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	go c.run(ctx)
}

func (c *idempotencyCleaner) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
}

func (c *idempotencyCleaner) stopLocked() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
}

func (c *idempotencyCleaner) run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().Add(-c.retention).UnixNano()
			cmd := &command.Command{Type: command.TypeIdempotencyCleanup, Timestamp: cutoff}
			_ = c.node.ApplyCommand(cmd)
		}
	}
}
