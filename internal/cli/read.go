package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

var consistencyModes = map[string]pb.ConsistencyMode{
	"linearizable":      pb.ConsistencyLinearizable,
	"stale":             pb.ConsistencyStale,
	"bounded-staleness": pb.ConsistencyBoundedStaleness,
}

type consistencyFlag struct{ name string }

func (f *consistencyFlag) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.name, "consistency", "linearizable", "linearizable, stale or bounded-staleness")
}

func (f *consistencyFlag) mode() (pb.ConsistencyMode, error) {
	mode, ok := consistencyModes[f.name]
	if !ok {
		return 0, usageError("unknown consistency %q", f.name)
	}
	return mode, nil
}

func newGetCommand(opts *options) *cobra.Command {
	var consistency consistencyFlag
	cmd := &cobra.Command{
		Use:   "get KEY",
		Short: "Print the value of a key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mode, err := consistency.mode()
			if err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.GetResponse, error) {
				return kv.Get(ctx, &pb.GetRequest{Namespace: opts.namespace, Key: []byte(args[0]), Consistency: mode})
			})
			if err != nil {
				return err
			}
			if !resp.Found {
				return notFoundError("key %q not found", args[0])
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "%s\n", resp.Value) })
		},
	}
	consistency.register(cmd)
	return cmd
}

func newExistsCommand(opts *options) *cobra.Command {
	var consistency consistencyFlag
	cmd := &cobra.Command{
		Use:   "exists KEY",
		Short: "Tell whether a key exists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mode, err := consistency.mode()
			if err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.ExistsResponse, error) {
				return kv.Exists(ctx, &pb.ExistsRequest{Namespace: opts.namespace, Key: []byte(args[0]), Consistency: mode})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, resp.Exists) })
		},
	}
	consistency.register(cmd)
	return cmd
}

func newListCommand(opts *options) *cobra.Command {
	var consistency consistencyFlag
	var prefix, startAfter string
	var limit int32
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List keys in order",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := consistency.mode()
			if err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.ListResponse, error) {
				return kv.List(ctx, &pb.ListRequest{
					Namespace: opts.namespace, Prefix: []byte(prefix), StartAfter: []byte(startAfter), Limit: limit, Consistency: mode,
				})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { printRecords(w, resp) })
		},
	}
	cmd.Flags().StringVar(&prefix, "prefix", "", "only keys with this prefix")
	cmd.Flags().StringVar(&startAfter, "start-after", "", "only keys after this one")
	cmd.Flags().Int32Var(&limit, "limit", 100, "most keys to return")
	consistency.register(cmd)
	return cmd
}

func printRecords(w io.Writer, resp *pb.ListResponse) {
	rows := make([][]string, 0, len(resp.Items))
	for i, item := range resp.Items {
		rows = append(rows, []string{string(item.Key), fmt.Sprint(item.ModRevision), remaining(item.ExpireAtUnixNano), string(resp.Values[i])})
	}
	table(w, []string{"KEY", "REVISION", "EXPIRES IN", "VALUE"}, rows)
	if resp.Truncated {
		fmt.Fprintf(w, "more keys follow, continue with --start-after %q\n", resp.Items[len(resp.Items)-1].Key)
	}
}
