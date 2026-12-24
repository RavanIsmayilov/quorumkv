package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"quorumkv/internal/storage"
)

func newInspectCommand(load configLoader) *cobra.Command {
	return &cobra.Command{
		Use:   "inspect-storage",
		Short: "Print what the data directory of a stopped node holds",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load()
			if err != nil {
				return err
			}
			report, err := storage.Inspect(cfg.DataDir)
			if err != nil {
				return err
			}
			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")
			return encoder.Encode(report)
		},
	}
}

func newVerifyCommand(load configLoader) *cobra.Command {
	return &cobra.Command{
		Use:   "verify-storage",
		Short: "Check the data directory of a stopped node for corruption",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := load()
			if err != nil {
				return err
			}
			if err := storage.Verify(cfg.DataDir); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "storage is consistent")
			return nil
		},
	}
}
