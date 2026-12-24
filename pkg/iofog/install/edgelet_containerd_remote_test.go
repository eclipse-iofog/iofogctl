package install

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRestartDeferredWasmEngine_WaitsForContainerd(t *testing.T) {
	var ran []string
	remoteEdgeletRunHook = func(_ *RemoteEdgelet, cmds []command) error {
		for _, cmd := range cmds {
			ran = append(ran, cmd.cmd)
		}
		return nil
	}
	t.Cleanup(func() { remoteEdgeletRunHook = nil })

	polled := 0
	remotePollScriptHook = func(_ *RemoteEdgelet, script string) error {
		if script != pkg.edgeletScriptProbeContainerdReady {
			t.Fatalf("unexpected probe script %q", script)
		}
		polled++
		return nil
	}
	t.Cleanup(func() { remotePollScriptHook = nil })

	agent := &RemoteEdgelet{
		defaultAgent: defaultAgent{name: "edge-node"},
		dir:          EdgeletScriptStageDir,
		cfg: EdgeletInstallConfig{
			ContainerEngine:        "edgelet",
			engineActive:           true,
			wasmDeferEngineRestart: true,
		},
	}

	if err := agent.restartDeferredWasmEngine(); err != nil {
		t.Fatalf("restartDeferredWasmEngine: %v", err)
	}

	joined := strings.Join(ran, " ")
	if !strings.Contains(joined, pkg.edgeletScriptRestartContainerd) {
		t.Fatalf("expected restart script in commands, got %v", ran)
	}
	require.Equal(t, 1, polled)
}

// An upgrade starts the new containerd later, with the service files that fit.
func TestRestartDeferredWasmEngine_SkippedForUpgrade(t *testing.T) {
	remoteEdgeletRunHook = func(_ *RemoteEdgelet, cmds []command) error {
		t.Fatalf("unexpected commands %v", cmds)
		return nil
	}
	t.Cleanup(func() { remoteEdgeletRunHook = nil })
	cfg := EdgeletInstallConfig{ContainerEngine: "edgelet", Version: "v2", engineActive: true, wasmDeferEngineRestart: true}
	cfg.SetRedeployState("v1")
	agent := &RemoteEdgelet{dir: EdgeletScriptStageDir, cfg: cfg}
	require.NoError(t, agent.restartDeferredWasmEngine())
}
