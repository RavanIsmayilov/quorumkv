package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newNamespaceCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "namespace", Short: "Manage namespaces"}
	cmd.AddCommand(newNamespaceCreateCommand(opts), newNamespaceListCommand(opts), newNamespaceDeleteCommand(opts))
	return cmd
}

func newNamespaceCreateCommand(opts *options) *cobra.Command {
	quota := &pb.NamespaceQuota{}
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a namespace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.CreateNamespaceRequest{Name: args[0]}
			if cmd.Flags().Changed("max-keys") || cmd.Flags().Changed("max-bytes") {
				req.Quota = quota
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).Namespace, func(ctx context.Context, ns pb.NamespaceServiceClient) (*pb.CreateNamespaceResponse, error) {
				return ns.CreateNamespace(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "created %s\n", resp.Info.Name) })
		},
	}
	cmd.Flags().Int64Var(&quota.MaxKeys, "max-keys", 0, "most keys, 0 for no limit")
	cmd.Flags().Int64Var(&quota.MaxBytes, "max-bytes", 0, "most bytes of values, 0 for no limit")
	return cmd
}

func newNamespaceListCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List namespaces",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).Namespace, func(ctx context.Context, ns pb.NamespaceServiceClient) (*pb.ListNamespacesResponse, error) {
				return ns.ListNamespaces(ctx, &pb.ListNamespacesRequest{})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) {
				rows := make([][]string, 0, len(resp.Namespaces))
				for _, info := range resp.Namespaces {
					rows = append(rows, []string{info.Name, fmt.Sprint(info.KeyCount), fmt.Sprint(info.StoredBytes)})
				}
				table(w, []string{"NAME", "KEYS", "BYTES"}, rows)
			})
		},
	}
}

func newNamespaceDeleteCommand(opts *options) *cobra.Command {
	var confirm, force bool
	cmd := &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete a namespace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirm(confirm, "this deletes the namespace"); err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).Namespace, func(ctx context.Context, ns pb.NamespaceServiceClient) (*pb.DeleteNamespaceResponse, error) {
				return ns.DeleteNamespace(ctx, &pb.DeleteNamespaceRequest{Name: args[0], Force: force, Confirm: confirm})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "deleted %s\n", args[0]) })
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm the deletion")
	cmd.Flags().BoolVar(&force, "force", false, "delete the keys of the namespace too")
	return cmd
}
