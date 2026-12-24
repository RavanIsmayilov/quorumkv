package cli

import (
	"time"

	"github.com/spf13/cobra"
)

type options struct {
	servers       []string
	adminServers  []string
	namespace     string
	token         string
	tokenFile     string
	timeout       time.Duration
	output        string
	tlsCA         string
	tlsSkipVerify bool
}

func NewRootCommand() *cobra.Command {
	opts := &options{}
	root := &cobra.Command{
		Use:           "quorumkvctl",
		Short:         "Work with the data and the nodes of a QuorumKV cluster",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	flags := root.PersistentFlags()
	flags.StringSliceVar(&opts.servers, "servers", []string{"127.0.0.1:9101", "127.0.0.1:9201", "127.0.0.1:9301"}, "client addresses of the nodes")
	flags.StringSliceVar(&opts.adminServers, "admin-servers", []string{"127.0.0.1:9102", "127.0.0.1:9202", "127.0.0.1:9302"}, "admin addresses of the nodes")
	flags.StringVarP(&opts.namespace, "namespace", "n", "default", "namespace of the keys")
	flags.StringVar(&opts.token, "token", "", "access token, by default QUORUMKV_TOKEN")
	flags.StringVar(&opts.tokenFile, "token-file", "", "file that holds the access token")
	flags.DurationVar(&opts.timeout, "timeout", 30*time.Second, "time limit of the whole command")
	flags.StringVarP(&opts.output, "output", "o", "text", "output format: text or json")
	flags.StringVar(&opts.tlsCA, "tls-ca", "", "certificate authority that signed the server certificates")
	flags.BoolVar(&opts.tlsSkipVerify, "tls-skip-verify", false, "accept any server certificate, for local development only")
	root.AddCommand(
		newPutCommand(opts), newGetCommand(opts), newDeleteCommand(opts), newExistsCommand(opts),
		newListCommand(opts), newBatchCommand(opts), newCASCommand(opts), newIncrementCommand(opts),
		newTTLCommand(opts), newWatchCommand(opts), newNamespaceCommand(opts), newClusterCommand(opts),
		newNodeCommand(opts), newMemberCommand(opts), newLeadershipCommand(opts), newSnapshotCommand(opts),
		newTokenCommand(opts), newExportCommand(opts), newImportCommand(opts), newVersionCommand(),
	)
	return root
}
