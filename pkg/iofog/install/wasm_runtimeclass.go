package install

import (
	"fmt"
	"strings"

	"github.com/eclipse-iofog/iofogctl/pkg/iofog/install/wasm"
	"github.com/eclipse-iofog/iofogctl/pkg/util"
)

type deployManifestWriter func(data []byte, prefix string) (path string, cleanup func(), err error)

type deployManifestApplier func(manifestPath string) error

// managedRuntimeClassMessage is part of the error that Edgelet returns when the
// Controller has already sent a RuntimeClass with the same name to the node.
const managedRuntimeClassMessage = "controller-managed runtime class occupies that name"

func isManagedRuntimeClassError(err error) bool {
	return err != nil && strings.Contains(err.Error(), managedRuntimeClassMessage)
}

func deployWasmRuntimeClasses(hostName string, cfg EdgeletInstallConfig, write deployManifestWriter, deploy deployManifestApplier) error {
	if !wasm.ShouldInstallWasm(cfg.wasmScope()) {
		return nil
	}

	handlers := wasm.ConfiguredHandlers(cfg.Wasm)
	if len(handlers) == 0 {
		return nil
	}

	for _, handler := range handlers {
		data, err := wasm.RuntimeClassManifest(handler)
		if err != nil {
			return err
		}

		prefix := "runtimeclass-" + handler
		path, cleanup, err := write(data, prefix)
		if err != nil {
			return fmt.Errorf("write RuntimeClass manifest for %s: %w", handler, err)
		}

		err = deploy(path)
		cleanup()
		if isManagedRuntimeClassError(err) {
			util.PrintInfo(fmt.Sprintf("RuntimeClass %s on %s is managed by the Controller; keeping it", handler, hostName))
			continue
		}
		if err != nil {
			return fmt.Errorf("deploy RuntimeClass %q on %s: %w", handler, hostName, err)
		}

		util.PrintInfo(fmt.Sprintf("RuntimeClass %s deployed on %s", handler, hostName))
	}
	return nil
}

// DeployWasmRuntimeClasses applies edgelet RuntimeClass manifests for configured WASM handlers.
func (agent *LocalEdgelet) DeployWasmRuntimeClasses() error {
	return deployWasmRuntimeClasses(agent.name, agent.cfg, agent.WriteDeployManifest, agent.DeployFromFile)
}

// DeployWasmRuntimeClasses applies edgelet RuntimeClass manifests for configured WASM handlers.
func (agent *RemoteEdgelet) DeployWasmRuntimeClasses() error {
	// Edgelet reports an error for a RuntimeClass of the Controller, but the deploy
	// goes on. Its output must not appear as an error then.
	deploy := func(manifestPath string) error {
		cmd := deployFromFileCommand(manifestPath)
		cmd.quiet = true
		return agent.run([]command{cmd})
	}
	return deployWasmRuntimeClasses(agent.name, agent.cfg, agent.WriteDeployManifest, deploy)
}
