package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type TLSConfig struct {
	Enabled            bool     `yaml:"enabled"`
	CertFile           string   `yaml:"cert_file"`
	KeyFile            string   `yaml:"key_file"`
	CAFile             string   `yaml:"ca_file"`
	ClientAuth         bool     `yaml:"client_auth"`
	MinVersion         string   `yaml:"min_version"`
	AllowedPeerIDs     []string `yaml:"allowed_peer_ids"`
	InsecureSkipVerify bool     `yaml:"insecure_skip_verify_dev_only"`
}

type RaftTimeouts struct {
	HeartbeatTimeout   time.Duration `yaml:"heartbeat_timeout"`
	ElectionTimeout    time.Duration `yaml:"election_timeout"`
	CommitTimeout      time.Duration `yaml:"commit_timeout"`
	LeaderLeaseTimeout time.Duration `yaml:"leader_lease_timeout"`
	ApplyTimeout       time.Duration `yaml:"apply_timeout"`
}

type SnapshotConfig struct {
	Threshold      uint64        `yaml:"threshold"`
	Interval       time.Duration `yaml:"interval"`
	RetentionCount int           `yaml:"retention_count"`
	TrailingLogs   uint64        `yaml:"trailing_logs"`
}

type StorageLimits struct {
	MaxKeySize      int   `yaml:"max_key_size"`
	MaxValueSize    int   `yaml:"max_value_size"`
	MaxBatchOps     int   `yaml:"max_batch_ops"`
	MaxBatchBytes   int   `yaml:"max_batch_bytes"`
	MaxNamespaceLen int   `yaml:"max_namespace_len"`
	MaxWatchBacklog int   `yaml:"max_watch_backlog"`
	MaxDatabaseSize int64 `yaml:"max_database_size"`
}

type NamespaceLimits struct {
	DefaultNamespace string `yaml:"default_namespace"`
	MaxKeysPerNS     int64  `yaml:"max_keys_per_namespace"`
	MaxBytesPerNS    int64  `yaml:"max_bytes_per_namespace"`
}

type TTLConfig struct {
	ScanInterval       time.Duration `yaml:"scan_interval"`
	BatchSize          int           `yaml:"batch_size"`
	ClockSkewTolerance time.Duration `yaml:"clock_skew_tolerance"`
}

type WatchConfig struct {
	RetainedEvents int `yaml:"retained_events"`
	ClientBuffer   int `yaml:"client_buffer"`
}

type AuthConfig struct {
	Enabled            bool          `yaml:"enabled"`
	BootstrapTokenFile string        `yaml:"bootstrap_token_file"`
	TokenTTLDefault    time.Duration `yaml:"token_ttl_default"`
}

type ReadConsistencyConfig struct {
	Default               string        `yaml:"default"`
	BoundedStalenessLimit time.Duration `yaml:"bounded_staleness_limit"`
}

type BootstrapConfig struct {
	Enabled bool     `yaml:"enabled"`
	Peers   []string `yaml:"peers"`
}

type Config struct {
	NodeID                       string                `yaml:"node_id"`
	ClusterID                    string                `yaml:"cluster_id"`
	DataDir                      string                `yaml:"data_dir"`
	ClientAddress                string                `yaml:"client_address"`
	AdminAddress                 string                `yaml:"admin_address"`
	RaftAddress                  string                `yaml:"raft_address"`
	MetricsAddress               string                `yaml:"metrics_address"`
	Bootstrap                    BootstrapConfig       `yaml:"bootstrap"`
	RaftTimeouts                 RaftTimeouts          `yaml:"raft_timeouts"`
	Snapshot                     SnapshotConfig        `yaml:"snapshot"`
	ReadConsistency              ReadConsistencyConfig `yaml:"read_consistency"`
	StorageLimits                StorageLimits         `yaml:"storage_limits"`
	NamespaceLimits              NamespaceLimits       `yaml:"namespace_limits"`
	TTL                          TTLConfig             `yaml:"ttl"`
	Watch                        WatchConfig           `yaml:"watch"`
	ClientTLS                    TLSConfig             `yaml:"client_tls"`
	AdminTLS                     TLSConfig             `yaml:"admin_tls"`
	RaftTLS                      TLSConfig             `yaml:"raft_tls"`
	Auth                         AuthConfig            `yaml:"auth"`
	LogLevel                     string                `yaml:"log_level"`
	ShutdownTimeout              time.Duration         `yaml:"shutdown_timeout"`
	MaxMessageSize               int                   `yaml:"max_message_size"`
	ReflectionEnabled            bool                  `yaml:"reflection_enabled_dev_only"`
	LeadershipTransferOnShutdown bool                  `yaml:"leadership_transfer_on_shutdown"`
}

func Default() *Config {
	return &Config{
		ClusterID:      "quorumkv-cluster",
		DataDir:        "./data",
		ClientAddress:  "127.0.0.1:8081",
		AdminAddress:   "127.0.0.1:8082",
		RaftAddress:    "127.0.0.1:8083",
		MetricsAddress: "127.0.0.1:8084",
		RaftTimeouts: RaftTimeouts{
			HeartbeatTimeout:   1 * time.Second,
			ElectionTimeout:    1 * time.Second,
			CommitTimeout:      50 * time.Millisecond,
			LeaderLeaseTimeout: 500 * time.Millisecond,
			ApplyTimeout:       5 * time.Second,
		},
		Snapshot: SnapshotConfig{
			Threshold:      8192,
			Interval:       2 * time.Minute,
			RetentionCount: 3,
			TrailingLogs:   10240,
		},
		ReadConsistency: ReadConsistencyConfig{
			Default:               "linearizable",
			BoundedStalenessLimit: 5 * time.Second,
		},
		StorageLimits: StorageLimits{
			MaxKeySize:      1024,
			MaxValueSize:    1 << 20,
			MaxBatchOps:     256,
			MaxBatchBytes:   4 << 20,
			MaxNamespaceLen: 128,
			MaxWatchBacklog: 4096,
			MaxDatabaseSize: 32 << 30,
		},
		NamespaceLimits: NamespaceLimits{
			DefaultNamespace: "default",
			MaxKeysPerNS:     10_000_000,
			MaxBytesPerNS:    16 << 30,
		},
		TTL: TTLConfig{
			ScanInterval:       1 * time.Second,
			BatchSize:          256,
			ClockSkewTolerance: 2 * time.Second,
		},
		Watch: WatchConfig{
			RetainedEvents: 10000,
			ClientBuffer:   256,
		},
		Auth: AuthConfig{
			Enabled:         true,
			TokenTTLDefault: 0,
		},
		LogLevel:        "info",
		ShutdownTimeout: 15 * time.Second,
		MaxMessageSize:  16 << 20,
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	applyEnvOverrides(cfg)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("QUORUMKV_NODE_ID"); v != "" {
		cfg.NodeID = v
	}
	if v := os.Getenv("QUORUMKV_CLUSTER_ID"); v != "" {
		cfg.ClusterID = v
	}
	if v := os.Getenv("QUORUMKV_AUTH_BOOTSTRAP_TOKEN_FILE"); v != "" {
		cfg.Auth.BootstrapTokenFile = v
	}
	if v := os.Getenv("QUORUMKV_CLIENT_TLS_CERT_FILE"); v != "" {
		cfg.ClientTLS.CertFile = v
	}
	if v := os.Getenv("QUORUMKV_CLIENT_TLS_KEY_FILE"); v != "" {
		cfg.ClientTLS.KeyFile = v
	}
	if v := os.Getenv("QUORUMKV_ADMIN_TLS_CERT_FILE"); v != "" {
		cfg.AdminTLS.CertFile = v
	}
	if v := os.Getenv("QUORUMKV_ADMIN_TLS_KEY_FILE"); v != "" {
		cfg.AdminTLS.KeyFile = v
	}
	if v := os.Getenv("QUORUMKV_RAFT_TLS_CERT_FILE"); v != "" {
		cfg.RaftTLS.CertFile = v
	}
	if v := os.Getenv("QUORUMKV_RAFT_TLS_KEY_FILE"); v != "" {
		cfg.RaftTLS.KeyFile = v
	}
	if v := os.Getenv("QUORUMKV_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("QUORUMKV_AUTH_ENABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Auth.Enabled = b
		}
	}
}

func (c *Config) Validate() error {
	if c.NodeID == "" {
		return fmt.Errorf("config: node_id is required")
	}
	if c.ClusterID == "" {
		return fmt.Errorf("config: cluster_id is required")
	}
	if c.DataDir == "" {
		return fmt.Errorf("config: data_dir is required")
	}
	addrs := map[string]string{
		"client_address":  c.ClientAddress,
		"admin_address":   c.AdminAddress,
		"raft_address":    c.RaftAddress,
		"metrics_address": c.MetricsAddress,
	}
	seen := map[string]string{}
	for name, addr := range addrs {
		if addr == "" {
			return fmt.Errorf("config: %s is required", name)
		}
		if other, ok := seen[addr]; ok {
			return fmt.Errorf("config: %s and %s both use address %s", name, other, addr)
		}
		seen[addr] = name
	}
	if c.Snapshot.RetentionCount < 1 {
		return fmt.Errorf("config: snapshot.retention_count must be at least 1")
	}
	if c.StorageLimits.MaxKeySize <= 0 || c.StorageLimits.MaxValueSize <= 0 {
		return fmt.Errorf("config: storage_limits key/value size must be positive")
	}
	if c.StorageLimits.MaxBatchOps <= 0 || c.StorageLimits.MaxBatchBytes <= 0 {
		return fmt.Errorf("config: storage_limits batch limits must be positive")
	}
	mode := strings.ToLower(c.ReadConsistency.Default)
	if mode != "linearizable" && mode != "stale" && mode != "bounded_staleness" {
		return fmt.Errorf("config: read_consistency.default must be linearizable, stale, or bounded_staleness")
	}
	if c.ClientTLS.Enabled && (c.ClientTLS.CertFile == "" || c.ClientTLS.KeyFile == "") {
		return fmt.Errorf("config: client_tls requires cert_file and key_file")
	}
	if c.AdminTLS.Enabled && (c.AdminTLS.CertFile == "" || c.AdminTLS.KeyFile == "") {
		return fmt.Errorf("config: admin_tls requires cert_file and key_file")
	}
	if c.RaftTLS.Enabled && (c.RaftTLS.CertFile == "" || c.RaftTLS.KeyFile == "") {
		return fmt.Errorf("config: raft_tls requires cert_file and key_file")
	}
	return nil
}
