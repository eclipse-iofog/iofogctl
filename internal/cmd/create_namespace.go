package cmd

import (
	create "github.com/eclipse-iofog/iofogctl/internal/create/namespace"
	"github.com/eclipse-iofog/iofogctl/pkg/util"
	"github.com/spf13/cobra"
)

func newCreateNamespaceCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "namespace NAME",
		Short: "Create a Namespace",
		Long: ex(`Create a Namespace.

A Namespace holds one cluster: one control plane and the edge nodes connected to it.

One %[1]s installation can manage any number of clusters, one per Namespace.`),
		Example: ex(`%[1]s create namespace NAME`),
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// Get name and namespace of agent
			name := args[0]

			// Run the command
			err := create.Execute(name)
			util.Check(err)

			util.PrintSuccess("Successfully created namespace " + name)
		},
	}

	return cmd
}
