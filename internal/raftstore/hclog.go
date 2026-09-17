package raftstore

import (
	"bytes"
	"log/slog"

	"github.com/hashicorp/go-hclog"
)

type slogWriter struct {
	logger *slog.Logger
}

func (w *slogWriter) Write(p []byte) (int, error) {
	line := bytes.TrimRight(p, "\n")
	if len(line) > 0 {
		w.logger.Debug("raft internal", "raft_log_line", string(line))
	}
	return len(p), nil
}

func newHCLogAdapter(logger *slog.Logger) hclog.Logger {
	return hclog.New(&hclog.LoggerOptions{
		Name:   "raft",
		Level:  hclog.Warn,
		Output: &slogWriter{logger: logger},
	})
}
