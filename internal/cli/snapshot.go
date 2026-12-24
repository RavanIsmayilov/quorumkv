package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newSnapshotCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "snapshot", Short: "Manage the snapshots of the first node that answers"}
	cmd.AddCommand(newSnapshotCreateCommand(opts), newSnapshotListCommand(opts), newSnapshotVerifyCommand(opts))
	return cmd
}

func newSnapshotCreateCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "create",
		Short: "Take a snapshot now",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.CreateSnapshotResponse, error) {
				return snapshots.CreateSnapshot(ctx, &pb.CreateSnapshotRequest{})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { printSnapshots(w, []*pb.SnapshotInfo{resp.Info}) })
		},
	}
}

func newSnapshotListCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List snapshots, newest first",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.ListSnapshotsResponse, error) {
				return snapshots.ListSnapshots(ctx, &pb.ListSnapshotsRequest{})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { printSnapshots(w, resp.Snapshots) })
		},
	}
}

func newSnapshotVerifyCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "verify ID",
		Short: "Check the checksum of a snapshot",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.VerifySnapshotResponse, error) {
				return snapshots.VerifySnapshot(ctx, &pb.VerifySnapshotRequest{ID: args[0]})
			})
			if err != nil {
				return err
			}
			if !resp.Valid {
				return preconditionError("snapshot %s is damaged: %s", args[0], resp.Detail)
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, resp.Detail) })
		},
	}
}

func printSnapshots(w io.Writer, snapshots []*pb.SnapshotInfo) {
	rows := make([][]string, 0, len(snapshots))
	for _, s := range snapshots {
		created := time.Unix(0, s.CreatedUnixNano).UTC().Format(time.RFC3339)
		rows = append(rows, []string{s.ID, created, fmt.Sprint(s.LastIndex), fmt.Sprint(s.GlobalRevision), fmt.Sprint(s.SizeBytes)})
	}
	table(w, []string{"ID", "CREATED", "INDEX", "REVISION", "BYTES"}, rows)
}
