package cmd

import (
	"github.com/spf13/cobra"
)

func newStopCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop",
		Short: "Stop a resource",
		Long:  "Stop a resource.",
	}

	// Add subcommands
	cmd.AddCommand(
		newStopApplicationCommand(),
		newStopMicroserviceCommand(),
	)
	return cmd
}
