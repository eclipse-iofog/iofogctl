package install

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eclipse-iofog/iofogctl/pkg/iofog/install/wasm"
)

// The install script on the host must find each shim where potctl has put it.
func TestRemotePrepareWasmUsesPathsOnHost(t *testing.T) {
	const agentName = "test-remote-wasm-paths"
	wasm.SetCacheRootForTest(t.TempDir())
	t.Cleanup(wasm.ResetCacheRootForTest)
	t.Cleanup(func() { _ = os.RemoveAll(WasmLocalStageDir(agentName)) })

	shim := filepath.Join(t.TempDir(), "containerd-shim-spin-v2")
	if err := os.WriteFile(shim, []byte("\x7fELF test shim"), 0o600); err != nil {
		t.Fatal(err)
	}

	uploaded := map[string][]byte{}
	remoteEdgeletRunHook = func(*RemoteEdgelet, []command) error { return nil }
	remoteEdgeletInstallFileHook = func(_ *RemoteEdgelet, destPath string, content []byte, _ string) error {
		uploaded[destPath] = content
		return nil
	}
	remoteQueryHook = func(string) (string, error) { return "", nil }
	t.Cleanup(func() {
		remoteEdgeletRunHook = nil
		remoteEdgeletInstallFileHook = nil
		remoteQueryHook = nil
	})

	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		Arch:            "arm64",
		ContainerEngine: "edgelet",
		DeploymentType:  "native",
		Wasm:            map[string]wasm.Pack{"spin": {Path: shim}},
	}
	procs, err := newDefaultEdgeletProcedures(EdgeletScriptStageDir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	agent := &RemoteEdgelet{
		defaultAgent: defaultAgent{name: agentName},
		dir:          EdgeletScriptStageDir,
		shareDir:     EdgeletShareDir("linux"),
		procs:        procs,
		cfg:          cfg,
	}
	if err := agent.PrepareWasm(context.Background(), "default"); err != nil {
		t.Fatalf("PrepareWasm: %v", err)
	}

	env := map[string]string{}
	for _, part := range strings.Fields(agent.cfg.wasmEnv) {
		key, value, _ := strings.Cut(part, "=")
		env[key] = value
	}
	for _, key := range []string{"EDGELET_WASM_BIN_SPIN", "EDGELET_WASM_MANIFEST"} {
		if _, ok := uploaded[env[key]]; env[key] == "" || !ok {
			t.Errorf("%s = %q was not uploaded", key, env[key])
		}
		if dir := path.Join(EdgeletScriptStageDir, "wasm"); path.Dir(env[key]) != dir {
			t.Errorf("%s = %q, want a file in %s", key, env[key], dir)
		}
	}
	var entries []wasmManifestEntry
	if err := json.Unmarshal(uploaded[path.Join(EdgeletScriptStageDir, "wasm", "manifest.json")], &entries); err != nil {
		t.Fatalf("uploaded manifest: %v", err)
	}
	if len(entries) != 1 || entries[0].Src != env["EDGELET_WASM_BIN_SPIN"] {
		t.Errorf("manifest = %+v, want src %q", entries, env["EDGELET_WASM_BIN_SPIN"])
	}
}
