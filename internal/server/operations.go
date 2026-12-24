package server

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"quorumkv/internal/metrics"
	"quorumkv/internal/node"
)

func operationsHandler(n *node.Node, registry *metrics.Metrics) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry.Registry(), promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !n.Cluster().QuorumAvailable() {
			http.Error(w, "no leader", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}
