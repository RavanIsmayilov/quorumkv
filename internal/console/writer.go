package console

import (
	"context"
	"sync"
	"time"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

const (
	writerKey       = "console:writes"
	writePause      = 600 * time.Millisecond
	waitingAfter    = 500 * time.Millisecond
	retryWritePause = 200 * time.Millisecond
)

type Writer struct {
	client *client.Client

	mu        sync.Mutex
	state     WriterState
	startedAt time.Time
	base      int64
	cancel    context.CancelFunc
}

func NewWriter(c *client.Client) *Writer {
	return &Writer{client: c}
}

func (w *Writer) State() WriterState {
	w.mu.Lock()
	defer w.mu.Unlock()
	state := w.state
	state.Waiting = state.Running && !w.startedAt.IsZero() && time.Since(w.startedAt) > waitingAfter
	return state
}

func (w *Writer) Start(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.state.Running {
		return
	}
	ctx, w.cancel = context.WithCancel(ctx)
	w.state = WriterState{Running: true}
	go w.run(ctx)
}

func (w *Writer) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.state.Running {
		return
	}
	w.cancel()
	w.state.Running, w.state.Waiting = false, false
}

func (w *Writer) run(ctx context.Context) {
	for ctx.Err() == nil {
		w.begin()
		value, ok := w.write(ctx)
		if !ok {
			return
		}
		w.acknowledge(ctx, value)
		sleep(ctx, writePause)
	}
}

func (w *Writer) write(ctx context.Context) (int64, bool) {
	meta := client.WriteMeta()
	for ctx.Err() == nil {
		resp, err := client.Call(ctx, w.client, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.IncrementResponse, error) {
			return kv.Increment(ctx, &pb.IncrementRequest{Meta: meta, Key: []byte(writerKey), Delta: 1})
		})
		if err == nil {
			return resp.Value, true
		}
		sleep(ctx, retryWritePause)
	}
	return 0, false
}

func (w *Writer) begin() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.startedAt = time.Now()
}

func (w *Writer) acknowledge(ctx context.Context, value int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	if w.state.Acknowledged == 0 {
		w.base = value - 1
	}
	w.state.Acknowledged++
	w.state.Lost = max(0, w.base+w.state.Acknowledged-value)
	w.state.LongestMillis = max(w.state.LongestMillis, time.Since(w.startedAt).Milliseconds())
	w.startedAt = time.Time{}
}

func sleep(ctx context.Context, duration time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(duration):
	}
}
