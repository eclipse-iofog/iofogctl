package cmd

import (
	"github.com/spf13/cobra"
)

func newDockerPruneCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prune",
		Short: "Remove unused data from resources",
		Long:  `Remove unused data, such as dangling images, from resources.`,
	}

	// Add subcommands
	cmd.AddCommand(
		newPruneAgentCommand(),
	)

	return cmd
}
