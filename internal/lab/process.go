package lab

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"quorumkv/internal/config"
)

const stopTimeout = 5 * time.Second

type process struct {
	binary     string
	configPath string
	logPath    string
	cfg        *config.Config

	mu     sync.Mutex
	cmd    *exec.Cmd
	exited chan struct{}
}

func newProcess(binary, configPath, logPath string, cfg *config.Config) *process {
	return &process{binary: binary, configPath: configPath, logPath: logPath, cfg: cfg}
}

func (p *process) runOnce(ctx context.Context, args ...string) error {
	output, err := exec.CommandContext(ctx, p.binary, append([]string{"--config", p.configPath}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", p.cfg.NodeID, args[0], err, output)
	}
	return nil
}

func (p *process) start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running() {
		return fmt.Errorf("%s is already running", p.cfg.NodeID)
	}
	logFile, err := os.OpenFile(p.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	cmd := exec.Command(p.binary, "--config", p.configPath, "start")
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", p.cfg.NodeID, err)
	}
	exited := make(chan struct{})
	p.cmd, p.exited = cmd, exited
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	return nil
}

func (p *process) kill() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.running() {
		return fmt.Errorf("%s is already stopped", p.cfg.NodeID)
	}
	if err := p.cmd.Process.Kill(); err != nil {
		return fmt.Errorf("stop %s: %w", p.cfg.NodeID, err)
	}
	<-p.exited
	return nil
}

func (p *process) terminate() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running() {
		_ = p.cmd.Process.Signal(syscall.SIGTERM)
	}
}

func (p *process) waitStopped() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.running() {
		return nil
	}
	select {
	case <-p.exited:
		return nil
	case <-time.After(stopTimeout):
		return p.cmd.Process.Kill()
	}
}

func (p *process) running() bool {
	if p.exited == nil {
		return false
	}
	select {
	case <-p.exited:
		return false
	default:
		return true
	}
}
