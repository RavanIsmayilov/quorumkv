package console

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const keepAlive = 15 * time.Second

type eventStream struct {
	writer  http.ResponseWriter
	control *http.ResponseController
}

func openStream(w http.ResponseWriter) *eventStream {
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Accel-Buffering", "no")
	return &eventStream{writer: w, control: http.NewResponseController(w)}
}

func (s *eventStream) send(name string, data []byte) error {
	if _, err := fmt.Fprintf(s.writer, "event: %s\ndata: %s\n\n", name, data); err != nil {
		return err
	}
	return s.control.Flush()
}

func (s *eventStream) sendJSON(name string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return s.send(name, data)
}

func (s *eventStream) forward(ctx context.Context, messages <-chan []byte) error {
	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return nil
		case message := <-messages:
			err = s.send("state", message)
		case <-ticker.C:
			err = s.send("ping", []byte("{}"))
		}
		if err != nil {
			return nil
		}
	}
}

func (a *API) untilClosed(r *http.Request) context.Context {
	ctx, cancel := context.WithCancel(r.Context())
	context.AfterFunc(a.life, cancel)
	return ctx
}
