package lab

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"quorumkv/internal/config"
	"quorumkv/internal/storage"
)

const (
	tokenWait  = 30 * time.Second
	tokenPause = 100 * time.Millisecond
)

type Options struct {
	Dir          string
	Nodes        int
	BasePort     int
	ServerBinary string
}

type Lab struct {
	tokenFile string
	order     []*process
	processes map[string]*process
}

func Open(ctx context.Context, opts Options) (*Lab, error) {
	dir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	opts.Dir = dir
	configs, err := writeConfigs(opts)
	if err != nil {
		return nil, err
	}
	lab := &Lab{tokenFile: tokenFile(dir), processes: make(map[string]*process, len(configs))}
	for _, cfg := range configs {
		p := newProcess(opts.ServerBinary, configFile(dir, cfg.NodeID), filepath.Join(dir, cfg.NodeID+".log"), cfg)
		lab.order = append(lab.order, p)
		lab.processes[cfg.NodeID] = p
	}
	if err := lab.prepare(ctx); err != nil {
		return nil, err
	}
	for _, p := range lab.order {
		if err := p.start(); err != nil {
			return nil, errors.Join(err, lab.Close())
		}
	}
	return lab, nil
}

func (l *Lab) prepare(ctx context.Context) error {
	first := l.order[0]
	if storage.MetadataExists(first.cfg.DataDir) {
		return nil
	}
	for _, p := range l.order[1:] {
		if err := p.runOnce(ctx, "init"); err != nil {
			return err
		}
	}
	return first.runOnce(ctx, "bootstrap", "--confirm")
}

func (l *Lab) Configs() []*config.Config {
	configs := make([]*config.Config, 0, len(l.order))
	for _, p := range l.order {
		configs = append(configs, p.cfg)
	}
	return configs
}

func (l *Lab) Token(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, tokenWait)
	defer cancel()
	for {
		content, err := os.ReadFile(l.tokenFile)
		if token := strings.TrimSpace(string(content)); err == nil && token != "" {
			return token, nil
		}
		select {
		case <-ctx.Done():
			return "", errors.New("the nodes did not create an access token, read their log files in the lab folder")
		case <-time.After(tokenPause):
		}
	}
}

func (l *Lab) Start(nodeID string) error {
	p, err := l.process(nodeID)
	if err != nil {
		return err
	}
	return p.start()
}

func (l *Lab) Stop(nodeID string) error {
	p, err := l.process(nodeID)
	if err != nil {
		return err
	}
	return p.kill()
}

func (l *Lab) Close() error {
	for _, p := range l.order {
		p.terminate()
	}
	var failures error
	for _, p := range l.order {
		failures = errors.Join(failures, p.waitStopped())
	}
	return failures
}

func (l *Lab) process(nodeID string) (*process, error) {
	p, ok := l.processes[nodeID]
	if !ok {
		return nil, fmt.Errorf("the lab has no node %s", nodeID)
	}
	return p, nil
}
