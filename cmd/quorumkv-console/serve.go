package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/grpc/credentials"

	"quorumkv/internal/config"
	"quorumkv/internal/console"
	"quorumkv/internal/transport"
)

type serveOptions struct {
	nodes     []string
	tokenFile string
	tlsCA     string
}

func newServeCommand(listen *listenOptions) *cobra.Command {
	opts := &serveOptions{}
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Show a cluster that is already running",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			members, err := parseMembers(opts.nodes)
			if err != nil {
				return err
			}
			token, err := opts.token()
			if err != nil {
				return err
			}
			creds, err := opts.credentials()
			if err != nil {
				return err
			}
			return runConsole(cmd.Context(), listen.consoleOptions(members), token, creds)
		},
	}
	flags := cmd.Flags()
	flags.StringArrayVar(&opts.nodes, "node", nil, "a node as id=client-address,admin-address, repeat it for every node")
	flags.StringVar(&opts.tokenFile, "token-file", "", "file with an admin token, by default QUORUMKV_TOKEN is used")
	flags.StringVar(&opts.tlsCA, "tls-ca", "", "certificate authority that signed the server certificates")
	return cmd
}

func (o *serveOptions) token() (string, error) {
	if o.tokenFile == "" {
		return os.Getenv("QUORUMKV_TOKEN"), nil
	}
	content, err := os.ReadFile(o.tokenFile)
	if err != nil {
		return "", fmt.Errorf("read token file: %w", err)
	}
	return strings.TrimSpace(string(content)), nil
}

func (o *serveOptions) credentials() (credentials.TransportCredentials, error) {
	if o.tlsCA == "" {
		return nil, nil
	}
	return transport.ClientCredentials(config.TLSConfig{Enabled: true, CAFile: o.tlsCA})
}

func parseMembers(nodes []string) ([]console.Member, error) {
	if len(nodes) == 0 {
		return nil, errors.New("pass --node for every node of the cluster")
	}
	members := make([]console.Member, 0, len(nodes))
	for _, node := range nodes {
		id, addresses, hasID := strings.Cut(node, "=")
		client, admin, hasBoth := strings.Cut(addresses, ",")
		if !hasID || !hasBoth || id == "" || client == "" || admin == "" {
			return nil, fmt.Errorf("--node %q must look like node1=127.0.0.1:9101,127.0.0.1:9102", node)
		}
		members = append(members, console.Member{ID: id, ClientAddress: client, AdminAddress: admin})
	}
	return members, nil
}
