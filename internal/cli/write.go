package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newPutCommand(opts *options) *cobra.Command {
	var ttl int64
	var contentType string
	cmd := &cobra.Command{
		Use:   "put KEY VALUE",
		Short: "Write a key",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.PutRequest{
				Meta: client.WriteMeta(), Namespace: opts.namespace, Key: []byte(args[0]), Value: []byte(args[1]),
				ContentType: contentType, TTLSeconds: ttl,
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.PutResponse, error) {
				return kv.Put(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "revision %d\n", resp.Metadata.Revision) })
		},
	}
	cmd.Flags().Int64Var(&ttl, "ttl", 0, "seconds until the key expires")
	cmd.Flags().StringVar(&contentType, "content-type", "", "content type of the value")
	return cmd
}

func newDeleteCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "delete KEY",
		Short: "Delete a key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.DeleteRequest{Meta: client.WriteMeta(), Namespace: opts.namespace, Key: []byte(args[0])}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.DeleteResponse, error) {
				return kv.Delete(ctx, req)
			})
			if err != nil {
				return err
			}
			if !resp.Existed {
				return notFoundError("key %q not found", args[0])
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, "deleted") })
		},
	}
}

func newIncrementCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "increment KEY [DELTA]",
		Short: "Add to a counter",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			delta := int64(1)
			if len(args) == 2 {
				parsed, err := strconv.ParseInt(args[1], 10, 64)
				if err != nil {
					return usageError("delta %q is not an integer", args[1])
				}
				delta = parsed
			}
			req := &pb.IncrementRequest{Meta: client.WriteMeta(), Namespace: opts.namespace, Key: []byte(args[0]), Delta: delta}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.IncrementResponse, error) {
				return kv.Increment(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, resp.Value) })
		},
	}
}

func newCASCommand(opts *options) *cobra.Command {
	var expectValue string
	var expectRevision uint64
	var expectMissing bool
	cmd := &cobra.Command{
		Use:   "cas KEY VALUE",
		Short: "Write a key only if it is in the expected state",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &pb.CompareAndSwapRequest{
				Meta: client.WriteMeta(), Namespace: opts.namespace, Key: []byte(args[0]), NewValue: []byte(args[1]),
				ExpectedValue: []byte(expectValue), ExpectedModRevision: expectRevision,
			}
			switch {
			case expectMissing:
				req.Condition = pb.CasNotExists
			case cmd.Flags().Changed("expect-revision"):
				req.Condition = pb.CasModRevision
			default:
				req.Condition = pb.CasValueEquals
			}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.CompareAndSwapResponse, error) {
				return kv.CompareAndSwap(ctx, req)
			})
			if err != nil {
				return err
			}
			if !resp.Succeeded {
				return preconditionError("key %q is not in the expected state", args[0])
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "revision %d\n", resp.NewRevision) })
		},
	}
	cmd.Flags().StringVar(&expectValue, "expect-value", "", "value that the key must have")
	cmd.Flags().Uint64Var(&expectRevision, "expect-revision", 0, "revision that the key must have")
	cmd.Flags().BoolVar(&expectMissing, "expect-missing", false, "the key must not exist")
	cmd.MarkFlagsMutuallyExclusive("expect-value", "expect-revision", "expect-missing")
	cmd.MarkFlagsOneRequired("expect-value", "expect-revision", "expect-missing")
	return cmd
}

type batchOperation struct {
	Type        string `json:"type"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	ContentType string `json:"content_type"`
	TTLSeconds  int64  `json:"ttl_seconds"`
}

func (b batchOperation) toMutation() (*pb.MutationOp, error) {
	op := &pb.MutationOp{Key: []byte(b.Key), Value: []byte(b.Value), ContentType: b.ContentType, TTLSeconds: b.TTLSeconds}
	switch b.Type {
	case "put":
		op.Type = pb.MutationPut
	case "delete":
		op.Type = pb.MutationDelete
	default:
		return nil, usageError("unknown batch operation %q for key %q", b.Type, b.Key)
	}
	return op, nil
}

func newBatchCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "batch FILE",
		Short: "Apply the puts and deletes of a JSON file as one write",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mutations, err := readBatch(args[0])
			if err != nil {
				return err
			}
			req := &pb.BatchMutateRequest{Meta: client.WriteMeta(), Namespace: opts.namespace, Ops: mutations}
			resp, err := call(cmd.Context(), opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.BatchMutateResponse, error) {
				return kv.BatchMutate(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) {
				fmt.Fprintf(w, "%d changes at revision %d\n", len(resp.Results), resp.TransactionRevision)
			})
		},
	}
}

func readBatch(path string) ([]*pb.MutationOp, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var operations []batchOperation
	if err := json.Unmarshal(data, &operations); err != nil {
		return nil, usageError("%s is not a batch file: %v", path, err)
	}
	mutations := make([]*pb.MutationOp, 0, len(operations))
	for _, operation := range operations {
		mutation, err := operation.toMutation()
		if err != nil {
			return nil, err
		}
		mutations = append(mutations, mutation)
	}
	return mutations, nil
}
