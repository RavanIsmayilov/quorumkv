package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newMemberCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "member", Short: "Change the members of the cluster"}
	cmd.AddCommand(newMemberAddCommand(opts), newMemberPromoteCommand(opts), newMemberDemoteCommand(opts), newMemberRemoveCommand(opts))
	return cmd
}

func newMemberAddCommand(opts *options) *cobra.Command {
	var voter bool
	cmd := &cobra.Command{
		Use:   "add NODE_ID RAFT_ADDRESS",
		Short: "Add a node, as a non-voter unless --voter is given",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.AddNodeResponse, error) {
				return cluster.AddNode(ctx, &pb.AddNodeRequest{NodeID: args[0], RaftAddress: args[1], Voter: voter})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "added %s\n", args[0]) })
		},
	}
	cmd.Flags().BoolVar(&voter, "voter", false, "let the node vote at once")
	return cmd
}

func newMemberPromoteCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "promote NODE_ID",
		Short: "Turn a non-voter into a voter",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.PromoteNodeResponse, error) {
				return cluster.PromoteNode(ctx, &pb.PromoteNodeRequest{NodeID: args[0]})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "promoted %s\n", args[0]) })
		},
	}
}

func newMemberDemoteCommand(opts *options) *cobra.Command {
	var confirm bool
	cmd := &cobra.Command{
		Use:   "demote NODE_ID",
		Short: "Turn a voter into a non-voter",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirm(confirm, "this lowers the fault tolerance"); err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.DemoteNodeResponse, error) {
				return cluster.DemoteNode(ctx, &pb.DemoteNodeRequest{NodeID: args[0], Confirm: confirm})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "demoted %s\n", args[0]) })
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm the change")
	return cmd
}

func newMemberRemoveCommand(opts *options) *cobra.Command {
	var confirm bool
	cmd := &cobra.Command{
		Use:   "remove NODE_ID",
		Short: "Remove a node",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirm(confirm, "this removes the node from the cluster"); err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.RemoveNodeResponse, error) {
				return cluster.RemoveNode(ctx, &pb.RemoveNodeRequest{NodeID: args[0], Confirm: confirm})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "removed %s\n", args[0]) })
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm the removal")
	return cmd
}

func newLeadershipCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "leadership", Short: "Move leadership"}
	cmd.AddCommand(&cobra.Command{
		Use:   "transfer [NODE_ID]",
		Short: "Hand leadership to a node, or to the most up to date one",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.TransferLeadershipRequest{}
			if len(args) == 1 {
				req.TargetNodeID = args[0]
			}
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.TransferLeadershipResponse, error) {
				return cluster.TransferLeadership(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, "leadership transferred") })
		},
	})
	return cmd
}
