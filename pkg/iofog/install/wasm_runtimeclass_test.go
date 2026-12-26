package install

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/eclipse-iofog/iofogctl/pkg/iofog/install/wasm"
)

func TestDeployWasmRuntimeClassesDeploysEachHandler(t *testing.T) {
	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		ContainerEngine: "edgelet",
		DeploymentType:  "native",
		Wasm: map[string]wasm.Pack{
			"spin":             {},
			"edgelet-wasmtime": {},
		},
	}

	var deployed []string
	err := deployWasmRuntimeClasses(
		"edge-1",
		cfg,
		func(data []byte, prefix string) (string, func(), error) {
			if !strings.HasPrefix(prefix, "runtimeclass-") {
				t.Fatalf("unexpected manifest prefix %q", prefix)
			}
			return "/tmp/" + prefix + ".yaml", func() {}, nil
		},
		func(path string) error {
			deployed = append(deployed, path)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("deployWasmRuntimeClasses: %v", err)
	}
	if len(deployed) != 2 {
		t.Fatalf("deployed = %v, want 2 manifests", deployed)
	}
	if deployed[0] != "/tmp/runtimeclass-edgelet-wasmtime.yaml" {
		t.Fatalf("first deploy path = %q", deployed[0])
	}
	if deployed[1] != "/tmp/runtimeclass-spin.yaml" {
		t.Fatalf("second deploy path = %q", deployed[1])
	}
}

func TestDeployWasmRuntimeClassesFromController(t *testing.T) {
	// The errors as they arrive over SSH and from a local command.
	managed := "\x1b[38;5;1m✘ cannot apply a local RuntimeClass named \"edgelet-wasmtime\" while a controller-managed runtime class occupies that name\x1b[0m\n"
	tests := []struct {
		name    string
		err     error
		wantErr bool
		want    int
	}{
		{"controller manages the name, SSH", errors.New("Error during SSH Session\n" + managed + "Process exited with status 5"), false, 2},
		{"controller manages the name, local", errors.New(managed), false, 2},
		{"another error", errors.New("runtimeclass is supported only when containerEngine=edgelet"), true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := EdgeletInstallConfig{
				HostOS:          "linux",
				ContainerEngine: "edgelet",
				DeploymentType:  "native",
				Wasm:            map[string]wasm.Pack{"edgelet-wasmtime": {}, "spin": {}},
			}
			deployed, cleaned := 0, 0
			err := deployWasmRuntimeClasses("edge-1", cfg,
				func(_ []byte, prefix string) (string, func(), error) {
					return "/tmp/" + prefix + ".yaml", func() { cleaned++ }, nil
				},
				func(path string) error {
					deployed++
					if strings.Contains(path, "edgelet-wasmtime") {
						return tt.err
					}
					return nil
				},
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if deployed != tt.want || cleaned != tt.want {
				t.Fatalf("deployed %d and cleaned up %d manifests, want %d", deployed, cleaned, tt.want)
			}
		})
	}
}

func TestDeployWasmRuntimeClassesSkipsWhenScopeGateClosed(t *testing.T) {
	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		ContainerEngine: "edgelet",
		DeploymentType:  "container",
		Wasm: map[string]wasm.Pack{
			"spin": {},
		},
	}

	called := false
	err := deployWasmRuntimeClasses(
		"edge-1",
		cfg,
		func([]byte, string) (string, func(), error) {
			called = true
			return "", func() {}, nil
		},
		func(string) error {
			called = true
			return nil
		},
	)
	if err != nil {
		t.Fatalf("deployWasmRuntimeClasses: %v", err)
	}
	if called {
		t.Fatal("expected RuntimeClass deploy to be skipped for container deploymentType")
	}
}

func TestPostInstallCommandsSplitBeforeBundled(t *testing.T) {
	procs, err := newDefaultEdgeletProcedures(EdgeletScriptStageDir, EdgeletInstallConfig{})
	if err != nil {
		t.Fatalf("newDefaultEdgeletProcedures: %v", err)
	}

	cfg := EdgeletInstallConfig{HostOS: "linux", ContainerEngine: "edgelet", DeploymentType: "native"}
	before := procs.postInstallCommandsBeforeBundled("edge-node", cfg, true)
	if len(before) != 4 {
		t.Fatalf("expected 4 pre-bundled post-install commands, got %d", len(before))
	}
	if !strings.Contains(before[3].cmd, "wait_edgelet_ready.sh") {
		t.Fatalf("expected wait_edgelet_ready as last pre-bundled step, got %q", before[3].cmd)
	}

	bundled := procs.postInstallBundledCommand("edge-node", cfg, true)
	if !strings.Contains(bundled.cmd, "bundled.sh") {
		t.Fatalf("expected bundled.sh command, got %q", bundled.cmd)
	}

	all := procs.postInstallCommands("edge-node", cfg, true)
	if len(all) != 5 {
		t.Fatalf("expected 5 post-install commands, got %d", len(all))
	}
}

func TestRemoteRuntimeClassOutputIsNotShown(t *testing.T) {
	agent, _ := remoteAgentWithShim(t, "test-runtimeclass-output")
	deploys := 0
	remoteEdgeletRunHook = func(_ *RemoteEdgelet, cmds []command) error {
		for _, cmd := range cmds {
			if strings.Contains(cmd.cmd, " deploy -f ") {
				deploys++
				require.True(t, cmd.quiet, cmd.cmd)
				return errors.New("Error: " + managedRuntimeClassMessage)
			}
		}
		return nil
	}
	require.NoError(t, agent.DeployWasmRuntimeClasses())
	require.Equal(t, 1, deploys)

	remoteEdgeletRunHook = func(_ *RemoteEdgelet, cmds []command) error {
		if strings.Contains(cmds[0].cmd, " deploy -f ") {
			return errors.New("Error: another problem")
		}
		return nil
	}
	require.ErrorContains(t, agent.DeployWasmRuntimeClasses(), "another problem")
}
