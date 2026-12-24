package install

// Engine restart state machine (P9-HYG-3). See 09-edgelet-install-hygiene.md §8.
//
// | Trigger                         | Who restarts containerd      | Wait for socket |
// |---------------------------------|------------------------------|-----------------|
// | Fresh install + WASM shims      | First start_edgelet only     | Go poll         |
// | Redeploy + WASM shim change     | Go restartDeferredWasmEngine | Go poll         |
// | Redeploy + other Edgelet version| install.sh stops, start_edgelet starts | Go poll |
// | Redeploy, no engine change      | Skip                         | Go poll only    |
//
// Shell settings: EDGELET_WASM_SKIP_RESTART, EDGELET_WASM_DEFER_ENGINE_RESTART.
// The edgelet service runs containerd. Edgelet v1.2.0-rc.1 and earlier have a
// second service for it, edgelet-containerd. The scripts handle both.

// HostInstallState captures host facts used to plan an engine restart.
type HostInstallState struct {
	EngineActive bool
	WasmChanged  bool
	EmbedOTA     bool
}

// EngineRestartPlan describes whether and when to restart containerd.
type EngineRestartPlan struct {
	Needed   bool
	Deferred bool
	Reason   string
}

// PlanEngineRestart decides containerd restart timing from install config and host state.
func PlanEngineRestart(cfg EdgeletInstallConfig, prior *HostInstallState) EngineRestartPlan {
	if cfg.containerEngine() != "edgelet" {
		return EngineRestartPlan{}
	}
	state := HostInstallState{}
	if prior != nil {
		state = *prior
	}
	if !state.EngineActive {
		state.EngineActive = cfg.engineActive
	}

	if state.EmbedOTA && state.EngineActive {
		return EngineRestartPlan{Needed: true, Deferred: true, Reason: "embed-ota"}
	}
	if state.WasmChanged && state.EngineActive {
		return EngineRestartPlan{Needed: true, Deferred: true, Reason: "wasm-changed"}
	}
	return EngineRestartPlan{}
}

func hostStateFromWasm(freshInstall bool, anyChanged bool) *HostInstallState {
	return &HostInstallState{
		EngineActive: !freshInstall,
		WasmChanged:  anyChanged,
	}
}
