package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newTTLCommand(opts *options) *cobra.Command {
	var set int64
	var remove bool
	cmd := &cobra.Command{
		Use:   "ttl KEY",
		Short: "Show, set or remove the expiry of a key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.TtlRequest{Meta: client.WriteMeta(), Namespace: opts.namespace, Key: []byte(args[0]), TTLSeconds: set, Operation: pb.TTLOpGet}
			if remove {
				req.Operation = pb.TTLOpRemove
			} else if set > 0 {
				req.Operation = pb.TTLOpSet
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.TtlResponse, error) {
				return kv.TTL(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, remaining(resp.Metadata.ExpireAtUnixNano)) })
		},
	}
	cmd.Flags().Int64Var(&set, "set", 0, "seconds until the key expires")
	cmd.Flags().BoolVar(&remove, "remove", false, "keep the key forever")
	cmd.MarkFlagsMutuallyExclusive("set", "remove")
	return cmd
}
