package install

import (
	"context"

	"github.com/eclipse-iofog/iofogctl/pkg/util"
)

func (agent *RemoteEdgelet) restartDeferredWasmEngine() error {
	if agent.cfg.needsUpgradeInstall() {
		// install.sh has stopped containerd. start_edgelet.sh starts it with the new shims.
		return nil
	}
	plan := PlanEngineRestart(agent.cfg, hostStateFromWasm(!agent.cfg.engineActive, agent.cfg.wasmDeferEngineRestart))
	if !plan.Deferred || !plan.Needed {
		return nil
	}

	util.PrintInfo("Restarting containerd for WASM shim update (may take up to 120s)")

	restartCmd := wrapBootstrapCommand(restartEdgeletContainerdCommand(agent.dir), agent.remoteBootstrapEnv(), true)
	if err := agent.run([]command{{
		cmd: restartCmd,
		msg: "Restarting containerd on " + agent.name,
	}}); err != nil {
		if !util.IsSSHSignalTerminated(err) {
			return err
		}
		if ready, checkErr := agent.remoteContainerdReady(); checkErr != nil {
			return err
		} else if !ready {
			return err
		}
		util.PrintInfo("containerd restart already in progress after interrupted SSH session")
	}

	return agent.pollContainerdReady(context.Background())
}

func (agent *RemoteEdgelet) remoteContainerdReady() (bool, error) {
	if remoteEdgeletRunHook != nil {
		return true, nil
	}
	if err := agent.ssh.Connect(); err != nil {
		return false, err
	}
	defer util.Log(agent.ssh.Disconnect)
	_, err := agent.ssh.Run(agent.remoteProbeCommand(pkg.edgeletScriptProbeContainerdReady))
	return err == nil, nil
}
