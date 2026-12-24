package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"quorumkv/internal/config"
	"quorumkv/internal/console"
	"quorumkv/internal/lab"
)

func newLabCommand(listen *listenOptions) *cobra.Command {
	opts := lab.Options{}
	cmd := &cobra.Command{
		Use:   "lab",
		Short: "Start a local cluster whose nodes can be stopped from the page",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			if opts.ServerBinary == "" {
				opts.ServerBinary = besideThisProgram("quorumkv-server")
			}
			cluster, err := lab.Open(cmd.Context(), opts)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, cluster.Close()) }()
			token, err := cluster.Token(cmd.Context())
			if err != nil {
				return err
			}
			options := listen.consoleOptions(labMembers(cluster.Configs()))
			options.Control = cluster
			return runConsole(cmd.Context(), options, token, nil)
		},
	}
	flags := cmd.Flags()
	flags.IntVar(&opts.Nodes, "nodes", 5, "number of nodes")
	flags.StringVar(&opts.Dir, "dir", "lab-data", "folder for the data and the logs of the nodes")
	flags.IntVar(&opts.BasePort, "base-port", 9100, "the nodes use this port range, 100 ports each")
	flags.StringVar(&opts.ServerBinary, "server-binary", "", "quorumkv-server program, by default the one beside this program")
	return cmd
}

func labMembers(configs []*config.Config) []console.Member {
	members := make([]console.Member, 0, len(configs))
	for _, cfg := range configs {
		members = append(members, console.Member{ID: cfg.NodeID, ClientAddress: cfg.ClientAddress, AdminAddress: cfg.AdminAddress})
	}
	return members
}

func besideThisProgram(name string) string {
	program, err := os.Executable()
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(program), name)
}
