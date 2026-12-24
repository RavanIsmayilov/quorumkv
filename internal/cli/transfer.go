package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

const (
	exportPageSize  = 500
	importBatchSize = 100
)

func newExportCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "export FILE",
		Short: "Write the keys of a namespace to a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			records, err := readNamespace(cmd.Context(), opts)
			if err != nil {
				return err
			}
			exported := archive{Namespace: opts.namespace, ExportUnixNano: time.Now().UnixNano(), Records: records}
			if err := exported.save(args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "exported %d keys\n", len(records))
			return nil
		},
	}
}

func readNamespace(ctx context.Context, opts *options) ([]archiveRecord, error) {
	records := []archiveRecord{}
	var after []byte
	for {
		page, err := call(ctx, opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.ListResponse, error) {
			return kv.List(ctx, &pb.ListRequest{Namespace: opts.namespace, StartAfter: after, Limit: exportPageSize})
		})
		if err != nil {
			return nil, err
		}
		for i, item := range page.Items {
			records = append(records, newArchiveRecord(item, page.Values[i]))
		}
		if !page.Truncated {
			return records, nil
		}
		after = page.Items[len(page.Items)-1].Key
	}
}

func newImportCommand(opts *options) *cobra.Command {
	var target, policy string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "import FILE",
		Short: "Write the keys of an export file to a namespace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source, err := loadArchive(args[0])
			if err != nil {
				return err
			}
			scoped := *opts
			scoped.namespace = target
			plan, err := planImport(cmd.Context(), &scoped, source.Records, policy)
			if err != nil {
				return err
			}
			if !dryRun {
				if err := plan.apply(cmd.Context(), &scoped); err != nil {
					return err
				}
			}
			return opts.print(cmd, plan, func(w io.Writer) {
				fmt.Fprintf(w, "%d keys to write, %d skipped, dry run %t\n", plan.Writes, plan.Skipped, dryRun)
			})
		},
	}
	cmd.Flags().StringVar(&target, "target-namespace", "", "namespace to write to")
	cmd.Flags().StringVar(&policy, "conflict", "fail", "what to do with keys that exist: overwrite, skip or fail")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "only show what would be written")
	_ = cmd.MarkFlagRequired("target-namespace")
	return cmd
}

type importPlan struct {
	Writes  int `json:"writes"`
	Skipped int `json:"skipped"`

	operations []*pb.MutationOp
}

func planImport(ctx context.Context, opts *options, records []archiveRecord, policy string) (*importPlan, error) {
	if !slices.Contains([]string{"overwrite", "skip", "fail"}, policy) {
		return nil, usageError("unknown conflict policy %q", policy)
	}
	plan := &importPlan{}
	now := time.Now()
	for chunk := range slices.Chunk(records, importBatchSize) {
		existing, err := lookup(ctx, opts, chunk)
		if err != nil {
			return nil, err
		}
		for i, record := range chunk {
			ttl, expired := record.ttlSeconds(now)
			if existing[i].Found && policy == "fail" {
				return nil, preconditionError("key %q already exists", record.Key)
			}
			if expired || existing[i].Found && policy == "skip" {
				plan.Skipped++
				continue
			}
			plan.Writes++
			plan.operations = append(plan.operations, &pb.MutationOp{
				Type: pb.MutationPut, Key: record.Key, Value: record.Value, ContentType: record.ContentType, TTLSeconds: ttl,
			})
		}
	}
	return plan, nil
}

func lookup(ctx context.Context, opts *options, records []archiveRecord) ([]*pb.GetResponse, error) {
	keys := make([][]byte, 0, len(records))
	for _, record := range records {
		keys = append(keys, record.Key)
	}
	resp, err := call(ctx, opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.BatchGetResponse, error) {
		return kv.BatchGet(ctx, &pb.BatchGetRequest{Namespace: opts.namespace, Keys: keys})
	})
	if err != nil {
		return nil, err
	}
	return resp.Items, nil
}

func (p *importPlan) apply(ctx context.Context, opts *options) error {
	for chunk := range slices.Chunk(p.operations, importBatchSize) {
		req := &pb.BatchMutateRequest{Meta: client.WriteMeta(), Namespace: opts.namespace, Ops: chunk}
		_, err := call(ctx, opts, opts.servers, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.BatchMutateResponse, error) {
			return kv.BatchMutate(ctx, req)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
