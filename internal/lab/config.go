package lab

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"quorumkv/internal/config"
)

const (
	minNodes     = 1
	maxNodes     = 9
	portsPerNode = 100
)

func writeConfigs(opts Options) ([]*config.Config, error) {
	if opts.Nodes < minNodes || opts.Nodes > maxNodes {
		return nil, fmt.Errorf("a lab has %d to %d nodes", minNodes, maxNodes)
	}
	configs := make([]*config.Config, 0, opts.Nodes)
	for i := range opts.Nodes {
		configs = append(configs, nodeConfig(opts, i))
	}
	first := configs[0]
	for _, peer := range configs[1:] {
		first.Bootstrap.Peers = append(first.Bootstrap.Peers, peer.NodeID+"@"+peer.RaftAddress)
	}
	for _, cfg := range configs {
		content, err := yaml.Marshal(cfg)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(configFile(opts.Dir, cfg.NodeID), content, 0o600); err != nil {
			return nil, err
		}
	}
	return configs, nil
}

func nodeConfig(opts Options, position int) *config.Config {
	address := func(offset int) string {
		return fmt.Sprintf("127.0.0.1:%d", opts.BasePort+position*portsPerNode+offset)
	}
	cfg := config.Default()
	cfg.NodeID = fmt.Sprintf("node%d", position+1)
	cfg.ClusterID = "quorumkv-lab"
	cfg.DataDir = filepath.Join(opts.Dir, cfg.NodeID)
	cfg.ClientAddress, cfg.AdminAddress = address(1), address(2)
	cfg.RaftAddress, cfg.MetricsAddress = address(3), address(4)
	cfg.Auth.BootstrapTokenFile = tokenFile(opts.Dir)
	cfg.LogLevel = "warn"
	return cfg
}

func configFile(dir, nodeID string) string { return filepath.Join(dir, nodeID+".yaml") }

func tokenFile(dir string) string { return filepath.Join(dir, "bootstrap-token.txt") }
