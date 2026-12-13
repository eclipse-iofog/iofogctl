package cmd

import (
	"github.com/spf13/cobra"
)

func newExecCommand() *cobra.Command {
	// Values accepted in resource type argument
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Open an exec session on a resource",
		Long:  `Open an exec session on a Microservice or an Agent.`,
	}

	// Add subcommands
	cmd.AddCommand(
		newExecMicroserviceCommand(),
		newExecAgentCommand(),
	)

	return cmd
}
