package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"quorumkv/internal/buildinfo"
)

func (o *options) print(cmd *cobra.Command, value any, text func(w io.Writer)) error {
	out := cmd.OutOrStdout()
	switch o.output {
	case "json":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	case "text":
		text(out)
		return nil
	default:
		return usageError("unknown output format %q", o.output)
	}
}

func table(w io.Writer, header []string, rows [][]string) {
	writer := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	defer writer.Flush()
	fmt.Fprintln(writer, strings.Join(header, "\t"))
	for _, row := range rows {
		fmt.Fprintln(writer, strings.Join(row, "\t"))
	}
}

func remaining(expireAtUnixNano int64) string {
	if expireAtUnixNano == 0 {
		return "never"
	}
	return time.Until(time.Unix(0, expireAtUnixNano)).Round(time.Second).String()
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "quorumkvctl", buildinfo.String())
		},
	}
}
