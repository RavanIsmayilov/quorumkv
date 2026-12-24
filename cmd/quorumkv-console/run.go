package main

import (
	"context"

	"google.golang.org/grpc/credentials"

	"quorumkv/internal/client"
	"quorumkv/internal/console"
)

func runConsole(ctx context.Context, opts console.Options, token string, creds credentials.TransportCredentials) error {
	connect := func(address func(console.Member) string) (*client.Client, error) {
		addresses := make([]string, 0, len(opts.Members))
		for _, member := range opts.Members {
			addresses = append(addresses, address(member))
		}
		return client.New(client.Options{Addresses: addresses, Token: token, TLS: creds})
	}
	kv, err := connect(func(m console.Member) string { return m.ClientAddress })
	if err != nil {
		return err
	}
	defer kv.Close()
	admin, err := connect(func(m console.Member) string { return m.AdminAddress })
	if err != nil {
		return err
	}
	defer admin.Close()
	opts.KV, opts.Admin = kv, admin
	if opts.Control != nil {
		opts.Writer = console.NewWriter(kv)
	}
	return console.Run(ctx, opts)
}
