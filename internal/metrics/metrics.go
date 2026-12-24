package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	RaftState               *prometheus.GaugeVec
	RaftTerm                prometheus.Gauge
	RaftCommitIndex         prometheus.Gauge
	RaftAppliedIndex        prometheus.Gauge
	RaftLeaderChanges       prometheus.Counter
	ReplicationLag          prometheus.Gauge
	PeerStatus              *prometheus.GaugeVec
	OperationCount          *prometheus.CounterVec
	OperationDuration       *prometheus.HistogramVec
	FailedOperations        *prometheus.CounterVec
	KeyCount                *prometheus.GaugeVec
	StoredBytes             *prometheus.GaugeVec
	SnapshotCount           prometheus.Counter
	SnapshotDuration        prometheus.Histogram
	TTLExpirationsPending   prometheus.Gauge
	TTLExpirationsComplete  prometheus.Counter
	WatchClients            prometheus.Gauge
	SlowConsumerDisconnects prometheus.Counter
	BoltTxDuration          *prometheus.HistogramVec

	registry *prometheus.Registry
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		RaftState: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_state", Help: "Current raft state as a value (0=Follower,1=Candidate,2=Leader,3=Shutdown).",
		}, nil),
		RaftTerm: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_current_term", Help: "Current raft term.",
		}),
		RaftCommitIndex: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_commit_index", Help: "Current raft commit index.",
		}),
		RaftAppliedIndex: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_applied_index", Help: "Current raft applied index.",
		}),
		RaftLeaderChanges: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "raft_leader_changes_total", Help: "Number of observed leadership changes.",
		}),
		ReplicationLag: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_replication_lag", Help: "Committed log entries that this node has not applied yet.",
		}),
		PeerStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "raft_peer_reachable", Help: "Whether a peer is reachable (1) or not (0).",
		}, []string{"peer_id"}),
		OperationCount: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "operations_total", Help: "Total operations processed.",
		}, []string{"operation", "result"}),
		OperationDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "quorumkv", Name: "operation_duration_seconds", Help: "Operation latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"operation"}),
		FailedOperations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "operations_failed_total", Help: "Total failed operations.",
		}, []string{"operation", "category"}),
		KeyCount: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "namespace_key_count", Help: "Key count per namespace.",
		}, []string{"namespace"}),
		StoredBytes: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "namespace_stored_bytes", Help: "Stored bytes per namespace.",
		}, []string{"namespace"}),
		SnapshotCount: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "snapshots_total", Help: "Total snapshots created.",
		}),
		SnapshotDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "quorumkv", Name: "snapshot_duration_seconds", Help: "Snapshot creation duration in seconds.",
			Buckets: prometheus.DefBuckets,
		}),
		TTLExpirationsPending: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "ttl_expirations_pending", Help: "Keys pending TTL expiration in the last scan.",
		}),
		TTLExpirationsComplete: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "ttl_expirations_completed_total", Help: "Total keys expired via TTL.",
		}),
		WatchClients: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "quorumkv", Name: "watch_clients", Help: "Currently connected watch clients.",
		}),
		SlowConsumerDisconnects: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "quorumkv", Name: "watch_slow_consumer_disconnects_total", Help: "Watch clients disconnected for being too slow.",
		}),
		BoltTxDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "quorumkv", Name: "boltdb_transaction_duration_seconds", Help: "BoltDB transaction duration in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"kind"}),
		registry: reg,
	}
	reg.MustRegister(
		m.RaftState, m.RaftTerm, m.RaftCommitIndex, m.RaftAppliedIndex, m.RaftLeaderChanges,
		m.ReplicationLag, m.PeerStatus, m.OperationCount, m.OperationDuration, m.FailedOperations,
		m.KeyCount, m.StoredBytes, m.SnapshotCount, m.SnapshotDuration,
		m.TTLExpirationsPending, m.TTLExpirationsComplete, m.WatchClients, m.SlowConsumerDisconnects,
		m.BoltTxDuration,
	)
	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

func (m *Metrics) SetKeyCount(namespace string, count int64) {
	m.KeyCount.WithLabelValues(namespace).Set(float64(count))
}

func (m *Metrics) SetStoredBytes(namespace string, bytes int64) {
	m.StoredBytes.WithLabelValues(namespace).Set(float64(bytes))
}

func (m *Metrics) IncOperations(opType string, ok bool) {
	result := "success"
	if !ok {
		result = "failure"
	}
	m.OperationCount.WithLabelValues(opType, result).Inc()
	if !ok {
		m.FailedOperations.WithLabelValues(opType, "apply_error").Inc()
	}
}

func (m *Metrics) ObserveExpirationPending(n int) {
	m.TTLExpirationsPending.Set(float64(n))
}

func (m *Metrics) IncExpirationCompleted(n int) {
	m.TTLExpirationsComplete.Add(float64(n))
}

func (m *Metrics) IncSlowConsumerDisconnect() {
	m.SlowConsumerDisconnects.Inc()
}

func (m *Metrics) SetWatchClients(n int) {
	m.WatchClients.Set(float64(n))
}

type RaftSnapshot struct {
	State        int
	Term         uint64
	CommitIndex  uint64
	AppliedIndex uint64
}

func (m *Metrics) SetRaft(s RaftSnapshot) {
	m.RaftState.WithLabelValues().Set(float64(s.State))
	m.RaftTerm.Set(float64(s.Term))
	m.RaftCommitIndex.Set(float64(s.CommitIndex))
	m.RaftAppliedIndex.Set(float64(s.AppliedIndex))
	m.ReplicationLag.Set(float64(s.CommitIndex - min(s.AppliedIndex, s.CommitIndex)))
}

func (m *Metrics) SetPeers(reachable map[string]bool) {
	m.PeerStatus.Reset()
	for id, up := range reachable {
		value := 0.0
		if up {
			value = 1
		}
		m.PeerStatus.WithLabelValues(id).Set(value)
	}
}

func (m *Metrics) ObserveOperation(operation string, elapsed time.Duration) {
	m.OperationDuration.WithLabelValues(operation).Observe(elapsed.Seconds())
}

func (m *Metrics) ObserveTransaction(kind string, elapsed time.Duration) {
	m.BoltTxDuration.WithLabelValues(kind).Observe(elapsed.Seconds())
}

func (m *Metrics) ObserveSnapshot(elapsed time.Duration) {
	m.SnapshotCount.Inc()
	m.SnapshotDuration.Observe(elapsed.Seconds())
}
