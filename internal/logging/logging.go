package logging

import (
	"log/slog"
	"os"
	"strings"
)

func New(level string, nodeID string, clusterID string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	logger := slog.New(handler)
	return logger.With(slog.String("node_id", nodeID), slog.String("cluster_id", clusterID))
}
