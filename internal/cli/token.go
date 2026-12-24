package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func newTokenCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "token", Short: "Manage access tokens"}
	cmd.AddCommand(newTokenCreateCommand(opts), newTokenListCommand(opts), newTokenRevokeCommand(opts))
	return cmd
}

func newTokenCreateCommand(opts *options) *cobra.Command {
	req := &pb.CreateTokenRequest{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a token and print it once",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.CreateTokenResponse, error) {
				return tokens.CreateToken(ctx, req)
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintln(w, resp.TokenValue) })
		},
	}
	cmd.Flags().StringSliceVar(&req.Permissions, "permissions", []string{"read"}, "read, write, watch, namespace_admin, cluster_inspect, cluster_admin, snapshot_admin")
	cmd.Flags().StringSliceVar(&req.Namespaces, "namespaces", nil, "namespaces that the token may use, all by default")
	cmd.Flags().Int64Var(&req.TTLSeconds, "ttl", 0, "seconds until the token expires")
	return cmd
}

func newTokenListCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List tokens without their secrets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.ListTokensResponse, error) {
				return tokens.ListTokens(ctx, &pb.ListTokensRequest{})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) {
				rows := make([][]string, 0, len(resp.Tokens))
				for _, token := range resp.Tokens {
					rows = append(rows, []string{token.TokenID, fmt.Sprint(token.Enabled), remaining(token.ExpiresUnixNano), strings.Join(token.Permissions, ",")})
				}
				table(w, []string{"ID", "ENABLED", "EXPIRES IN", "PERMISSIONS"}, rows)
			})
		},
	}
}

func newTokenRevokeCommand(opts *options) *cobra.Command {
	var confirm bool
	cmd := &cobra.Command{
		Use:   "revoke TOKEN_ID",
		Short: "Revoke a token on every node",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirm(confirm, "this revokes the token"); err != nil {
				return err
			}
			resp, err := call(cmd.Context(), opts, opts.adminServers, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.RevokeTokenResponse, error) {
				return tokens.RevokeToken(ctx, &pb.RevokeTokenRequest{TokenID: args[0]})
			})
			if err != nil {
				return err
			}
			return opts.print(cmd, resp, func(w io.Writer) { fmt.Fprintf(w, "revoked %s\n", args[0]) })
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm the revocation")
	return cmd
}
