package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	"quorumkv/internal/config"
	"quorumkv/internal/grpcapi"
	"quorumkv/internal/metrics"
	"quorumkv/internal/node"
)

type Server struct {
	cfg    *config.Config
	logger *slog.Logger
	node   *node.Node

	client     *grpc.Server
	admin      *grpc.Server
	operations *http.Server
	listeners  listeners
}

type listeners struct {
	client, admin, operations net.Listener
}

func Open(cfg *config.Config, logger *slog.Logger) (*Server, error) {
	bound, err := listen(cfg)
	if err != nil {
		return nil, err
	}
	registry := metrics.New()
	n, err := node.Open(cfg, logger, registry)
	if err != nil {
		bound.close()
		return nil, err
	}
	s := &Server{cfg: cfg, logger: logger, node: n, listeners: bound}
	if err := s.build(registry); err != nil {
		bound.close()
		return nil, errors.Join(err, n.Shutdown(false))
	}
	return s, nil
}

func (s *Server) build(registry *metrics.Metrics) (err error) {
	if s.client, err = grpcapi.BuildClientServer(s.node); err != nil {
		return err
	}
	if s.admin, err = grpcapi.BuildAdminServer(s.node); err != nil {
		return err
	}
	s.operations = &http.Server{Handler: operationsHandler(s.node, registry), ReadHeaderTimeout: 5 * time.Second}
	return nil
}

func (s *Server) Node() *node.Node { return s.node }

func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("node started",
		"client_address", s.cfg.ClientAddress, "admin_address", s.cfg.AdminAddress,
		"raft_address", s.cfg.RaftAddress, "metrics_address", s.cfg.MetricsAddress)
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return s.client.Serve(s.listeners.client) })
	group.Go(func() error { return s.admin.Serve(s.listeners.admin) })
	group.Go(func() error {
		if err := s.operations.Serve(s.listeners.operations); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	group.Go(func() error {
		<-ctx.Done()
		return s.shutdown()
	})
	return group.Wait()
}

func (s *Server) shutdown() error {
	s.logger.Info("node stopping")
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
	defer cancel()
	s.node.WatchRegistry().CloseAll()
	stopGracefully(ctx, s.client)
	stopGracefully(ctx, s.admin)
	return errors.Join(s.node.Shutdown(s.cfg.LeadershipTransferOnShutdown), s.operations.Shutdown(ctx))
}

func stopGracefully(ctx context.Context, server *grpc.Server) {
	done := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		server.Stop()
	}
}

func listen(cfg *config.Config) (listeners, error) {
	var bound listeners
	for address, target := range map[string]*net.Listener{
		cfg.ClientAddress:  &bound.client,
		cfg.AdminAddress:   &bound.admin,
		cfg.MetricsAddress: &bound.operations,
	} {
		listener, err := net.Listen("tcp", address)
		if err != nil {
			bound.close()
			return listeners{}, fmt.Errorf("server: listen %s: %w", address, err)
		}
		*target = listener
	}
	return bound, nil
}

func (l listeners) close() {
	for _, listener := range []net.Listener{l.client, l.admin, l.operations} {
		if listener != nil {
			_ = listener.Close()
		}
	}
}
