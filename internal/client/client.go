package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"quorumkv/internal/auth"
	"quorumkv/internal/grpcapi/pb"
)

var reconnect = grpc.ConnectParams{
	Backoff:           backoff.Config{BaseDelay: 100 * time.Millisecond, Multiplier: 1.6, Jitter: 0.2, MaxDelay: time.Second},
	MinConnectTimeout: 2 * time.Second,
}

type Options struct {
	Addresses []string
	Token     string
	TLS       credentials.TransportCredentials
}

type Client struct {
	opts  Options
	mu    sync.Mutex
	conns map[string]*grpc.ClientConn
}

func New(opts Options) (*Client, error) {
	if len(opts.Addresses) == 0 {
		return nil, fmt.Errorf("client: at least one server address is required")
	}
	return &Client{opts: opts, conns: make(map[string]*grpc.ClientConn)}, nil
}

func (c *Client) connFor(address string) (*grpc.ClientConn, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if conn, ok := c.conns[address]; ok {
		return conn, nil
	}
	creds := c.opts.TLS
	if creds == nil {
		creds = insecure.NewCredentials()
	}
	conn, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(creds),
		grpc.WithDefaultCallOptions(grpc.ForceCodec(pb.Codec{})),
		grpc.WithConnectParams(reconnect),
	)
	if err != nil {
		return nil, fmt.Errorf("client: dial %s: %w", address, err)
	}
	c.conns[address] = conn
	return conn, nil
}

func (c *Client) Authorize(ctx context.Context) context.Context {
	if c.opts.Token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.opts.Token)
}

func (c *Client) Close() error {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
	return nil
}

func (c *Client) KV(address string) (pb.KeyValueServiceClient, error) {
	conn, err := c.connFor(address)
	if err != nil {
		return nil, err
	}
	return pb.NewKeyValueServiceClient(conn), nil
}

func (c *Client) Namespace(address string) (pb.NamespaceServiceClient, error) {
	conn, err := c.connFor(address)
	if err != nil {
		return nil, err
	}
	return pb.NewNamespaceServiceClient(conn), nil
}

func (c *Client) Cluster(address string) (pb.ClusterServiceClient, error) {
	conn, err := c.connFor(address)
	if err != nil {
		return nil, err
	}
	return pb.NewClusterServiceClient(conn), nil
}

func (c *Client) Snapshot(address string) (pb.SnapshotServiceClient, error) {
	conn, err := c.connFor(address)
	if err != nil {
		return nil, err
	}
	return pb.NewSnapshotServiceClient(conn), nil
}

func (c *Client) Auth(address string) (pb.AuthServiceClient, error) {
	conn, err := c.connFor(address)
	if err != nil {
		return nil, err
	}
	return pb.NewAuthServiceClient(conn), nil
}

func (c *Client) Addresses() []string {
	return c.opts.Addresses
}

func (c *Client) TokenID() string {
	tokenID, _, err := auth.ParseTokenValue(c.opts.Token)
	if err != nil {
		return ""
	}
	return tokenID
}
