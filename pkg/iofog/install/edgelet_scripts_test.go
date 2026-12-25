package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eclipse-iofog/iofogctl/pkg/iofog/install/wasm"
	"github.com/eclipse-iofog/iofogctl/pkg/util"
)

func TestEdgeletScriptLayerOrder(t *testing.T) {
	names := edgeletScriptNames()
	wantAfterInstall := -1
	wantWasm := -1
	wantInitUnits := -1
	for i, name := range names {
		switch name {
		case pkg.edgeletScriptInstall:
			wantAfterInstall = i
		case pkg.edgeletScriptInstallWasmRuntimes:
			wantWasm = i
		case pkg.edgeletScriptInstallInitUnits:
			wantInitUnits = i
		}
	}
	if wantAfterInstall < 0 || wantWasm < 0 || wantInitUnits < 0 {
		t.Fatalf("missing expected scripts in %v", names)
	}
	if wantAfterInstall >= wantWasm || wantWasm >= wantInitUnits {
		t.Fatalf("expected install -> wasm -> init_units order, got indices install=%d wasm=%d init=%d in %v",
			wantAfterInstall, wantWasm, wantInitUnits, names)
	}
}

func TestPreInstallCommandsIncludeWasmWhenConfigured(t *testing.T) {
	util.SetEdgeletReleaseBaseForTest("https://example.com/download")
	util.SetEdgeletBinaryVersionForTest("v1.0.0-rc.8")
	t.Cleanup(func() {
		util.ResetEdgeletReleaseBaseForTest()
		util.ResetEdgeletBinaryVersionForTest()
	})

	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		Arch:            "amd64",
		ContainerEngine: "edgelet",
		DeploymentType:  "native",
		Wasm: map[string]wasm.Pack{
			"spin": {URL: "https://example.invalid/spin.tar.gz"},
		},
	}
	procs, err := newDefaultEdgeletProcedures(EdgeletScriptStageDir, cfg)
	if err != nil {
		t.Fatalf("newDefaultEdgeletProcedures: %v", err)
	}

	pre := procs.preInstallCommands("edge-node", cfg, true)
	if len(pre) != 5 {
		t.Fatalf("expected 5 pre-install commands with wasm, got %d", len(pre))
	}
	if !strings.Contains(pre[4].cmd, pkg.edgeletScriptInstallWasmRuntimes) {
		t.Fatalf("expected wasm install command, got %q", pre[4].cmd)
	}

	cfg.Wasm = nil
	pre = procs.preInstallCommands("edge-node", cfg, true)
	if len(pre) != 4 {
		t.Fatalf("expected 4 pre-install commands without wasm, got %d", len(pre))
	}
}

func TestInstallScriptOTAParity(t *testing.T) {
	content, err := loadEdgeletScript(pkg.edgeletScriptInstall)
	if err != nil {
		t.Fatalf("load install.sh: %v", err)
	}
	for _, needle := range []string{
		"replace_staged_edgelet_binary",
		"stage_pending_install_receipt",
		"commit_pending_install_receipt",
		"write_previous_release",
		"edgelet_cli_version",
		"--upgrade",
		"--rollback",
	} {
		if !strings.Contains(content, needle) {
			t.Fatalf("install.sh missing OTA parity marker %q", needle)
		}
	}
	if strings.Contains(content, "stop_edgelet_service") {
		t.Fatalf("install.sh must not stop control itself; replace_staged_edgelet_binary drains first")
	}
	if !strings.Contains(content, "Skipping daemon start (--skip-start); use start_edgelet.sh") {
		t.Fatalf("install.sh missing --skip-start handling on upgrade path")
	}

	embedLib, err := loadEdgeletScript("lib/embed.sh")
	if err != nil {
		t.Fatalf("load lib/embed.sh: %v", err)
	}
	for _, needle := range []string{
		"drop_other_runtime",
		"stop_for_replace",
		"replace_staged_edgelet_binary",
	} {
		if !strings.Contains(embedLib, needle) {
			t.Fatalf("lib/embed.sh missing %q", needle)
		}
	}

	service, err := loadEdgeletScript("lib/service.sh")
	if err != nil {
		t.Fatalf("load lib/service.sh: %v", err)
	}
	for _, needle := range []string{
		"check_service_started",
		"binary_uses_one_service",
		"restart_edgelet_services",
		"restart_embedded_containerd",
		"may take up to 120s",
		"restart --no-block edgelet-containerd",
		"wait_edgelet_containerd_ready",
	} {
		if !strings.Contains(service, needle) {
			t.Fatalf("lib/service.sh missing %q", needle)
		}
	}
	if strings.Contains(service, `prefix="${_field}.version:"`) {
		t.Fatalf("lib/service.sh uses broken awk prefix (trailing colon with -F': ')")
	}
	if !strings.Contains(service, `key="${_field}.version"`) {
		t.Fatalf("lib/service.sh missing fixed edgelet_version_field awk key")
	}

	start, err := loadEdgeletScript(pkg.edgeletScriptStartEdgelet)
	if err != nil {
		t.Fatalf("load start_edgelet.sh: %v", err)
	}
	if !strings.Contains(start, "restart_edgelet_services") {
		t.Fatalf("start_edgelet.sh must restart a running Edgelet")
	}
	if !strings.Contains(start, "commit_pending_install_receipt") {
		t.Fatalf("start_edgelet.sh must commit the install receipt after services start")
	}
	if !strings.Contains(start, "--no-wait") || !strings.Contains(start, "EDGELET_START_NO_WAIT") {
		t.Fatalf("start_edgelet.sh missing --no-wait remote bootstrap flag")
	}

	for _, name := range []string{
		pkg.edgeletScriptProbeContainerdReady,
		pkg.edgeletScriptProbeEdgeletReady,
	} {
		content, err := loadEdgeletScript(name)
		if err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
		if strings.Contains(content, "sleep ") {
			t.Fatalf("%s must not contain sleep loops", name)
		}
	}
	restartContainerd, err := loadEdgeletScript(pkg.edgeletScriptRestartContainerd)
	if err != nil {
		t.Fatalf("load restart_edgelet_containerd.sh: %v", err)
	}
	if !strings.Contains(restartContainerd, "EDGELET_START_NO_WAIT") {
		t.Fatalf("restart_edgelet_containerd.sh must set EDGELET_START_NO_WAIT")
	}
	if !strings.Contains(restartContainerd, "restart_embedded_containerd") {
		t.Fatalf("restart_edgelet_containerd.sh must call restart_embedded_containerd")
	}
	if strings.Contains(restartContainerd, "sleep ") {
		t.Fatalf("restart_edgelet_containerd.sh must not contain sleep loops")
	}
	if probeContainerd, err := loadEdgeletScript(pkg.edgeletScriptProbeContainerdReady); err != nil {
		t.Fatalf("load probe_containerd_ready.sh: %v", err)
	} else if !strings.Contains(probeContainerd, "edgelet_containerd_socket_ready") {
		t.Fatalf("probe_containerd_ready.sh missing socket ready check")
	}
	if probeEdgelet, err := loadEdgeletScript(pkg.edgeletScriptProbeEdgeletReady); err != nil {
		t.Fatalf("load probe_edgelet_ready.sh: %v", err)
	} else if !strings.Contains(probeEdgelet, "edgelet_unit_active") {
		t.Fatalf("probe_edgelet_ready.sh missing unit active check")
	}

	waitReady, err := loadEdgeletScript(pkg.edgeletScriptWaitEdgeletReady)
	if err != nil {
		t.Fatalf("load wait_edgelet_ready.sh: %v", err)
	}
	if !strings.Contains(waitReady, "wait_for_expected_daemon_version") {
		t.Fatalf("wait_edgelet_ready.sh missing daemon.version receipt check")
	}
	for _, needle := range []string{
		"LOCAL_API_STARTING",
		"Local API is starting",
		"runtime.engineReady",
		"edgelet_api_socket_ready",
	} {
		if !strings.Contains(waitReady, needle) {
			t.Fatalf("wait_edgelet_ready.sh missing v1.0.1 readiness marker %q", needle)
		}
	}

	wasmInstall, err := loadEdgeletScript(pkg.edgeletScriptInstallWasmRuntimes)
	if err != nil {
		t.Fatalf("load install_wasm_runtimes.sh: %v", err)
	}
	if !strings.Contains(wasmInstall, "restart_embedded_containerd") {
		t.Fatalf("install_wasm_runtimes.sh must use restart_embedded_containerd")
	}
	if strings.Contains(wasmInstall, "systemctl restart edgelet-containerd") {
		t.Fatalf("install_wasm_runtimes.sh must not call systemctl restart inline")
	}
	if !strings.Contains(wasmInstall, "EDGELET_WASM_DEFER_ENGINE_RESTART") {
		t.Fatalf("install_wasm_runtimes.sh must honor deferred engine restart from potctl")
	}
}

func TestEdgeletRedeployInstallFlags(t *testing.T) {
	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		ContainerEngine: "edgelet",
		Version:         "v1.0.1",
	}
	cfg.SetRedeployState("v1.0.0")
	flags, err := cfg.nativeInstallFlags()
	if err != nil {
		t.Fatalf("nativeInstallFlags: %v", err)
	}
	joined := strings.Join(flags, " ")
	if !strings.Contains(joined, "--upgrade") {
		t.Fatalf("expected --upgrade for version bump redeploy, got %v", flags)
	}

	cfg.SetRedeployState("v1.0.1")
	flags, err = cfg.nativeInstallFlags()
	if err != nil {
		t.Fatalf("nativeInstallFlags: %v", err)
	}
	joined = strings.Join(flags, " ")
	if strings.Contains(joined, "--upgrade") {
		t.Fatalf("did not expect --upgrade for same-version redeploy, got %v", flags)
	}

	cfg.SetRedeployState("")
	flags, err = cfg.nativeInstallFlags()
	if err != nil {
		t.Fatalf("nativeInstallFlags: %v", err)
	}
	joined = strings.Join(flags, " ")
	if strings.Contains(joined, "--upgrade") {
		t.Fatalf("did not expect --upgrade when installed version is unknown, got %v", flags)
	}
}

func TestRemotePostInstallStartEdgeletNoWait(t *testing.T) {
	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		Arch:            "amd64",
		ContainerEngine: "edgelet",
		DeploymentType:  "native",
	}
	procs, err := newDefaultEdgeletProcedures(EdgeletScriptStageDir, cfg)
	if err != nil {
		t.Fatalf("newDefaultEdgeletProcedures: %v", err)
	}

	remotePost := procs.postInstallCommandsBeforeBundled("edge-node", cfg, true)
	if len(remotePost) < 2 {
		t.Fatalf("expected post-install commands, got %d", len(remotePost))
	}
	if !strings.Contains(remotePost[1].cmd, pkg.edgeletScriptStartEdgelet) {
		t.Fatalf("expected start_edgelet command, got %q", remotePost[1].cmd)
	}
	if !strings.Contains(remotePost[1].cmd, "--no-wait") {
		t.Fatalf("remote start must pass --no-wait, got %q", remotePost[1].cmd)
	}

	localPost := procs.postInstallCommandsBeforeBundled("local", cfg, false)
	if strings.Contains(localPost[1].cmd, "--no-wait") {
		t.Fatalf("local start must not pass --no-wait, got %q", localPost[1].cmd)
	}
}

func TestBinaryShUsesPinnedFlavorRepo(t *testing.T) {
	script := filepath.Join("..", "..", "..", "assets", "edgelet", "scripts", "lib", "binary.sh")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flavor.env"), []byte("EDGELET_GITHUB_REPO=Datasance/edgelet\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := githubRepoFromBinarySh(t, script, dir, ""); got != "Datasance/edgelet" {
		t.Fatalf("pinned repo = %q, want Datasance/edgelet", got)
	}
	if got := githubRepoFromBinarySh(t, script, dir, "other/edgelet"); got != "other/edgelet" {
		t.Fatalf("explicit EDGELET_GITHUB_REPO = %q, want other/edgelet", got)
	}

	empty := t.TempDir()
	if got := githubRepoFromBinarySh(t, script, empty, ""); got != "eclipse-iofog/edgelet" {
		t.Fatalf("default repo = %q, want eclipse-iofog/edgelet", got)
	}
}

func githubRepoFromBinarySh(t *testing.T, script, scriptDir, explicit string) string {
	t.Helper()
	cmd := exec.Command("sh", "-c", `. "$1"; printf '%s' "$GITHUB_REPO"`, "sh", script)
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "EDGELET_GITHUB_REPO=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "SCRIPT_DIR="+scriptDir)
	if explicit != "" {
		env = append(env, "EDGELET_GITHUB_REPO="+explicit)
	}
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("source binary.sh: %v", err)
	}
	return string(out)
}

func TestEdgeletScriptNamesIncludeProbeScripts(t *testing.T) {
	names := edgeletScriptNames()
	want := []string{
		pkg.edgeletScriptProbeContainerdReady,
		pkg.edgeletScriptProbeEdgeletReady,
	}
	for _, script := range want {
		found := false
		for _, name := range names {
			if name == script {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("edgeletScriptNames missing %q in %v", script, names)
		}
	}
}
