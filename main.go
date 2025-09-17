package main

import (
	"github.com/spf13/cobra"
	"github.com/tommy/dex-push/cmd/syncing"
	"github.com/tommy/dex-push/cmd/version"
	"log"
)

func main() {
	cmd := &cobra.Command{
		Use:   "parse",
		Short: "parse swap trade from database",
	}

	cmd.AddCommand(
		syncing.NewSyncingCommand(),
		version.NewCommand(),
	)

	if err := cmd.ExecuteContext(cmd.Context()); err != nil {
		log.Fatalf("failed to execute command: %v", err)
	}
}
