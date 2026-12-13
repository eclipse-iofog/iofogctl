package cmd

import (
	"github.com/spf13/cobra"
)

func newCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a resource",
		Long:  `Create a resource in a cluster.`,
	}

	// Add subcommands
	cmd.AddCommand(
		newCreateNamespaceCommand(),
		newCreateAuthGroupCommand(),
	)
	return cmd
}
