package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"quorumkv/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := cli.NewRootCommand().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "error:", cli.Message(err))
		os.Exit(cli.ExitCode(err))
	}
}
