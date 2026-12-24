package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"quorumkv/internal/buildinfo"
	"quorumkv/internal/config"
	"quorumkv/internal/logging"
	"quorumkv/internal/node"
	"quorumkv/internal/server"
	"quorumkv/internal/storage"
)

func newRootCommand() *cobra.Command {
	var configPath string
	root := &cobra.Command{
		Use:           "quorumkv-server",
		Short:         "Run and maintain a QuorumKV node",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVar(&configPath, "config", "", "path to the node configuration file")
	load := func() (*config.Config, error) {
		if configPath == "" {
			return nil, errors.New("--config is required")
		}
		return config.Load(configPath)
	}
	root.AddCommand(
		newInitCommand(load), newBootstrapCommand(load), newStartCommand(load),
		newInspectCommand(load), newVerifyCommand(load), newVersionCommand(),
	)
	return root
}

type configLoader func() (*config.Config, error)

func newInitCommand(load configLoader) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create the data directory of this node",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load()
			if err != nil {
				return err
			}
			if storage.MetadataExists(cfg.DataDir) {
				_, err := storage.ValidateNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID)
				return err
			}
			if _, err := storage.InitializeNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "initialized %s in %s\n", cfg.NodeID, cfg.DataDir)
			return nil
		},
	}
}

func newBootstrapCommand(load configLoader) *cobra.Command {
	var confirm bool
	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Create a new cluster from this node and its configured peers",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !confirm {
				return errors.New("bootstrap creates a new cluster, pass --confirm to continue")
			}
			cfg, err := load()
			if err != nil {
				return err
			}
			return node.Bootstrap(cfg, logging.New(cfg.LogLevel, cfg.NodeID, cfg.ClusterID))
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm that a new cluster should be created")
	return cmd
}

func newStartCommand(load configLoader) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start this node and serve until it is stopped",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load()
			if err != nil {
				return err
			}
			srv, err := server.Open(cfg, logging.New(cfg.LogLevel, cfg.NodeID, cfg.ClusterID))
			if err != nil {
				return err
			}
			return srv.Run(cmd.Context())
		},
	}
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "quorumkv-server", buildinfo.String())
		},
	}
}
