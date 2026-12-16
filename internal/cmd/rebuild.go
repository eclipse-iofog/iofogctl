package cmd

import (
	"github.com/spf13/cobra"
)

func newRebuildCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rebuild",
		Short: "Rebuild a microservice or system microservice",
		Long:  "Rebuild a microservice or system microservice.",
	}

	// Add subcommands
	cmd.AddCommand(
		newRebuildMicroserviceCommand(),
		newRebuildSystemMicroserviceCommand(),
	)
	return cmd
}
