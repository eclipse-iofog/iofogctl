package install

import (
	"github.com/eclipse-iofog/iofogctl/pkg/util"
)

func (agent *LocalEdgelet) restartDeferredWasmEngine() error {
	if agent.cfg.needsUpgradeInstall() {
		// install.sh has stopped containerd. start_edgelet.sh starts it with the new shims.
		return nil
	}
	plan := PlanEngineRestart(agent.cfg, hostStateFromWasm(!agent.cfg.engineActive, agent.cfg.wasmDeferEngineRestart))
	if !plan.Deferred || !plan.Needed {
		return nil
	}

	util.PrintInfo("Restarting containerd for WASM shim update (may take up to 120s)")
	cmd := wrapBootstrapCommand(restartEdgeletContainerdCommand(agent.dir), agent.cfg.bootstrapEnv(true), true)
	if _, err := util.Exec("", "sh", "-c", cmd); err != nil {
		if !util.IsSSHSignalTerminated(err) {
			return err
		}
	}

	return pollContainerdReadyLocal(agent.dir)
}
