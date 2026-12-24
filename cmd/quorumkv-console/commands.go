package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"quorumkv/internal/buildinfo"
	"quorumkv/internal/console"
)

type listenOptions struct {
	address      string
	allowedHosts []string
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "quorumkv-console",
		Short:         "Show a QuorumKV cluster in the browser",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	listen := &listenOptions{}
	flags := root.PersistentFlags()
	flags.StringVar(&listen.address, "listen", "127.0.0.1:8090", "address of the console page")
	flags.StringSliceVar(&listen.allowedHosts, "allowed-host", nil, "another host name that may open the console")
	root.AddCommand(newServeCommand(listen), newLabCommand(listen), newVersionCommand())
	return root
}

func (o *listenOptions) consoleOptions(members []console.Member) console.Options {
	return console.Options{
		Listen: o.address, AllowedHosts: o.allowedHosts, Members: members,
		Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "quorumkv-console", buildinfo.String())
		},
	}
}
