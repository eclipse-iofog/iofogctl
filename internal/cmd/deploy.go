package cmd

import (
	"errors"

	"github.com/eclipse-iofog/iofogctl/internal/deploy"
	"github.com/eclipse-iofog/iofogctl/pkg/util"
	"github.com/spf13/cobra"
)

func newDeployCommand() *cobra.Command {
	// Instantiate options
	opt := &deploy.Options{}

	// Instantiate command
	cmd := &cobra.Command{
		Use: "deploy",
		Example: ex(`%[1]s deploy -f ecn.yaml
          application-template.yaml
          application.yaml
          microservice.yaml
          catalog.yaml
          model.yaml
          knowledge.yaml
          runtimeclass.yaml
          microservice-template.yaml
          volume.yaml
          secret.yaml
          configmap.yaml
          service.yaml
          volume-mount.yaml`),

		Args:  cobra.ExactArgs(0),
		Short: "Create or update resources from a YAML file",
		Long: ex(`Create or update the resources described in a YAML file.

One file can hold several documents of different kinds. %[1]s applies them in dependency order, not file order, so a Secret is created before the workload that uses it.
Visit %[2]s to view all YAML specifications usable with this command.`, util.GetCliDocsUrl()),
		Run: func(cmd *cobra.Command, args []string) {
			var err error
			opt.Namespace, err = cmd.Flags().GetString("namespace")
			util.Check(err)

			// Check file
			if opt.InputFile == "" {
				util.Check(errors.New("provided empty value for input file via the -f flag"))
			}

			// Execute command
			err = deploy.Execute(opt)
			util.Check(err)

			util.PrintSuccess("Successfully deployed resources")
		},
	}

	// Register flags
	cmd.Flags().StringVarP(&opt.InputFile, "file", "f", "", pkg.flagDescYaml)
	cmd.Flags().BoolVar(&opt.NoCache, "no-cache", false, "Disable caching for OfflineImage images after download")
	cmd.Flags().IntVar(&opt.TransferPool, "transfer-pool", 2, "Maximum number of concurrent OfflineImage transfers")
	cmd.Flags().BoolVar(&opt.PatchModel, "patch-model", false, "Patch only spec.models on Microservice YAML (catalog PATCH). Controller decides whether the workload is rebuilt.")
	cmd.Flags().BoolVar(&opt.PatchKnowledge, "patch-knowledge", false, "Patch only spec.knowledge on Microservice YAML (catalog PATCH). Controller rebuilds on empty↔non-empty catalog or bindPath/permissions change; item-only changes do not rebuild. Combinable with --patch-model.")

	return cmd
}
