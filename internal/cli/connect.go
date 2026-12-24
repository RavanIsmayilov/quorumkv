package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"google.golang.org/grpc/credentials"

	"quorumkv/internal/client"
	"quorumkv/internal/config"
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

func call[S, R any](ctx context.Context, o *options, addresses []string, open client.Stub[S], request func(ctx context.Context, service S) (R, error)) (R, error) {
	c, err := o.connect(addresses)
	if err != nil {
		var none R
		return none, err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	return client.Call(ctx, c, open, request)
}
