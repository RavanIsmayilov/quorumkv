package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/credentials"

	"quorumkv/internal/client"
	"quorumkv/internal/config"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/transport"
)

func (o *options) resolveToken() (string, error) {
	if o.token != "" {
		return o.token, nil
	}
	if o.tokenFile != "" {
		data, err := os.ReadFile(o.tokenFile)
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	return os.Getenv("QUORUMKV_TOKEN"), nil
}

func (o *options) credentials() (credentials.TransportCredentials, error) {
	if o.tlsCA == "" && !o.tlsSkipVerify {
		return nil, nil
	}
	return transport.ClientCredentials(config.TLSConfig{
		Enabled: true, CAFile: o.tlsCA, InsecureSkipVerify: o.tlsSkipVerify,
	})
}

func (o *options) connect(addresses []string) (*client.Client, error) {
	token, err := o.resolveToken()
	if err != nil {
		return nil, err
	}
	creds, err := o.credentials()
	if err != nil {
		return nil, err
	}
	return client.New(client.Options{Addresses: addresses, Token: token, TLS: creds})
}

type stub[S any] func(c *client.Client, address string) (S, error)

func kvStub(c *client.Client, address string) (pb.KeyValueServiceClient, error) { return c.KV(address) }

func namespaceStub(c *client.Client, address string) (pb.NamespaceServiceClient, error) {
	return c.Namespace(address)
}

func clusterStub(c *client.Client, address string) (pb.ClusterServiceClient, error) {
	return c.Cluster(address)
}

func snapshotStub(c *client.Client, address string) (pb.SnapshotServiceClient, error) {
	return c.Snapshot(address)
}

func authStub(c *client.Client, address string) (pb.AuthServiceClient, error) { return c.Auth(address) }

func call[S, R any](ctx context.Context, o *options, addresses []string, open stub[S], request func(ctx context.Context, service S) (R, error)) (R, error) {
	var response R
	c, err := o.connect(addresses)
	if err != nil {
		return response, err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	err = c.WithLeaderRetry(ctx, func(ctx context.Context, address string) error {
		service, err := open(c, address)
		if err != nil {
			return err
		}
		response, err = request(ctx, service)
		return err
	})
	return response, err
}

func writeMeta() *pb.RequestMeta {
	return &pb.RequestMeta{RequestID: uuid.NewString(), IdempotencyKey: uuid.NewString()}
}
