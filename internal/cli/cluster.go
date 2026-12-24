package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newClusterCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "cluster", Short: "Inspect the cluster"}
	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show the leader and the members",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.ClusterStatusResponse, error) {
				return cluster.ClusterStatus(ctx, &pb.ClusterStatusRequest{})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { printCluster(w, resp) })
		},
	})
	return cmd
}

func printCluster(w io.Writer, status *pb.ClusterStatusResponse) {
	leader := status.LeaderID
	if leader == "" {
		leader = "none"
	}
	fmt.Fprintf(w, "cluster %s, leader %s, term %d, commit index %d\n", status.ClusterID, leader, status.CurrentTerm, status.CommitIndex)
	rows := make([][]string, 0, len(status.Peers))
	for _, peer := range status.Peers {
		rows = append(rows, []string{peer.NodeID, peer.RaftAddress, fmt.Sprint(peer.Voter), fmt.Sprint(peer.Reachable)})
	}
	table(w, []string{"NODE", "RAFT ADDRESS", "VOTER", "REACHABLE"}, rows)
}

type nodeRow struct {
	Address string                 `json:"address"`
	Status  *pb.NodeStatusResponse `json:"status,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

func newNodeCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "node", Short: "Inspect the nodes"}
	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Ask every node for its own state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := opts.connect(opts.adminServers)
			if err != nil {
				return err
			}
			defer c.Close()
			ctx, cancel := context.WithTimeout(c.Authorize(cmd.Context()), opts.timeout)
			defer cancel()
			rows := make([]nodeRow, 0, len(opts.adminServers))
			for _, address := range opts.adminServers {
				rows = append(rows, askNode(ctx, c, address))
			}
			return opts.print(cmd, rows, func(w io.Writer) { printNodes(w, rows) })
		},
	})
	return cmd
}

func askNode(ctx context.Context, c *client.Client, address string) nodeRow {
	service, err := c.Cluster(address)
	if err != nil {
		return nodeRow{Address: address, Error: Message(err)}
	}
	status, err := service.NodeStatus(ctx, &pb.NodeStatusRequest{})
	if err != nil {
		return nodeRow{Address: address, Error: Message(err)}
	}
	return nodeRow{Address: address, Status: status}
}

func printNodes(w io.Writer, nodes []nodeRow) {
	rows := make([][]string, 0, len(nodes))
	for _, node := range nodes {
		if node.Status == nil {
			rows = append(rows, []string{node.Address, "unreachable", "", "", "", ""})
			continue
		}
		s := node.Status
		rows = append(rows, []string{node.Address, s.NodeID, s.RaftState, fmt.Sprint(s.CurrentTerm), fmt.Sprint(s.AppliedIndex), fmt.Sprint(s.Revision)})
	}
	table(w, []string{"ADDRESS", "NODE", "STATE", "TERM", "APPLIED", "REVISION"}, rows)
}
