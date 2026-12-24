package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"quorumkv/internal/grpcapi/pb"
)

var eventNames = map[pb.WatchEventType]string{
	pb.WatchEventPut:       "put",
	pb.WatchEventDelete:    "delete",
	pb.WatchEventExpire:    "expire",
	pb.WatchEventIncrement: "increment",
	pb.WatchEventBatch:     "batch",
}

func newWatchCommand(opts *options) *cobra.Command {
	var key, prefix string
	var since uint64
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Print changes as they happen, until interrupted",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &pb.WatchRequest{
				Namespace: opts.namespace, Key: []byte(key), Prefix: []byte(prefix),
				WholeNamespace: key == "" && prefix == "", StartRevision: since, WithValues: true,
			}
			return watch(cmd, opts, req)
		},
	}
	cmd.Flags().StringVar(&key, "key", "", "watch one key")
	cmd.Flags().StringVar(&prefix, "prefix", "", "watch the keys with this prefix")
	cmd.Flags().Uint64Var(&since, "since-revision", 0, "first replay the changes after this revision")
	cmd.MarkFlagsMutuallyExclusive("key", "prefix")
	return cmd
}

func watch(cmd *cobra.Command, opts *options, req *pb.WatchRequest) error {
	c, err := opts.connect(opts.servers)
	if err != nil {
		return err
	}
	defer c.Close()
	var lastErr error
	for _, address := range c.Addresses() {
		service, err := c.KV(address)
		if err != nil {
			return err
		}
		lastErr = follow(cmd, c.Authorize(cmd.Context()), opts, service, req)
		if status.Code(lastErr) != codes.Unavailable {
			return lastErr
		}
	}
	return lastErr
}

func follow(cmd *cobra.Command, ctx context.Context, opts *options, service pb.KeyValueServiceClient, req *pb.WatchRequest) error {
	stream, err := service.Watch(ctx, req)
	if err != nil {
		return err
	}
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) || ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
		if resp.CompactedRevision > 0 {
			return preconditionError("changes before revision %d are no longer kept", resp.CompactedRevision)
		}
		req.StartRevision = resp.Event.Revision
		if err := printEvent(cmd, opts, resp.Event); err != nil {
			return err
		}
	}
}

func printEvent(cmd *cobra.Command, opts *options, event *pb.WatchEvent) error {
	return opts.print(cmd, event, func(w io.Writer) {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", event.Revision, eventNames[event.Type], event.Key, event.Value)
	})
}
