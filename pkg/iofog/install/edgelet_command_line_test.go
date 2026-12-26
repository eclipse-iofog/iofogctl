package install

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/eclipse-iofog/iofogctl/pkg/iofog/install/wasm"
)

// remoteAgentWithShim is an agent whose configuration installs a WebAssembly
// shim. The returned slice gets every command that is sent to the host.
func remoteAgentWithShim(t *testing.T, name string) (*RemoteEdgelet, *[]string) {
	t.Helper()
	wasm.SetCacheRootForTest(t.TempDir())
	t.Cleanup(wasm.ResetCacheRootForTest)
	t.Cleanup(func() { _ = os.RemoveAll(WasmLocalStageDir(name)) })
	shim := filepath.Join(t.TempDir(), "containerd-shim-spin-v2")
	require.NoError(t, os.WriteFile(shim, []byte("\x7fELF test shim"), 0o600))

	ran := &[]string{}
	remoteEdgeletRunHook = func(_ *RemoteEdgelet, cmds []command) error {
		for _, cmd := range cmds {
			*ran = append(*ran, cmd.cmd)
		}
		return nil
	}
	remoteEdgeletInstallFileHook = func(*RemoteEdgelet, string, []byte, string) error { return nil }
	// The embedded engine of the earlier version runs
	remoteQueryHook = func(cmd string) (string, error) {
		*ran = append(*ran, cmd)
		if strings.Contains(cmd, "installed_version") {
			return "v1.1.5", nil
		}
		return "", nil
	}
	remotePollScriptHook = func(agent *RemoteEdgelet, script string) error {
		*ran = append(*ran, agent.remoteProbeCommand(script))
		return nil
	}
	t.Cleanup(func() {
		remoteEdgeletRunHook = nil
		remoteEdgeletInstallFileHook = nil
		remoteQueryHook = nil
		remotePollScriptHook = nil
	})

	cfg := EdgeletInstallConfig{
		HostOS:          "linux",
		Arch:            "amd64",
		Version:         "v1.2.0",
		ContainerEngine: "edgelet",
		DeploymentType:  "native",
		Wasm:            map[string]wasm.Pack{"spin": {Path: shim}},
	}
	procs, err := newDefaultEdgeletProcedures(EdgeletScriptStageDir, cfg)
	require.NoError(t, err)
	return &RemoteEdgelet{
		defaultAgent: defaultAgent{name: name},
		dir:          EdgeletScriptStageDir,
		shareDir:     EdgeletShareDir("linux"),
		procs:        procs,
		cfg:          cfg,
	}, ran
}

// When Edgelet v1.1.5 and earlier stop, they kill every process that has a shim
// name and the containerd socket in its command line.
func requireNotTakenForShim(t *testing.T, commands []string) {
	t.Helper()
	for _, cmd := range commands {
		if strings.Contains(cmd, "containerd-shim-") && strings.Contains(cmd, "/run/edgelet/containerd.sock") {
			t.Errorf("Edgelet v1.1.5 takes this command for a shim and kills it: %s", cmd)
		}
	}
}

func TestDeployCommandsAreNotTakenForShims(t *testing.T) {
	agent, ran := remoteAgentWithShim(t, "test-shim-command-line")
	require.NoError(t, agent.PrepareWasm(context.Background(), "default"))
	require.NoError(t, agent.Bootstrap())
	require.NoError(t, agent.Uninstall(true))

	all := strings.Join(*ran, "\n")
	require.Contains(t, all, "--upgrade")
	require.Contains(t, all, "EDGELET_WASM_NAME_SPIN=containerd-shim-spin-v2")
	requireNotTakenForShim(t, *ran)
}

func TestLocalDeployCommandsAreNotTakenForShims(t *testing.T) {
	remote, _ := remoteAgentWithShim(t, "test-local-shim-command-line")
	require.NoError(t, remote.PrepareWasm(context.Background(), "default"))
	agent := &LocalEdgelet{defaultAgent: defaultAgent{name: "local"}, cfg: remote.cfg, procs: remote.procs}

	ran := []string{agent.edgeletCommand("edgelet deploy -f manifest", "")}
	for _, useSudo := range []bool{true, false} {
		cmds := agent.procs.preInstallCommands("local", agent.cfg, useSudo)
		cmds = append(cmds, agent.procs.postInstallCommandsBeforeBundled("local", agent.cfg, useSudo)...)
		cmds = append(cmds, agent.procs.postInstallBundledCommand("local", agent.cfg, useSudo))
		for _, cmd := range cmds {
			ran = append(ran, cmd.cmd)
		}
	}
	require.Contains(t, strings.Join(ran, "\n"), "EDGELET_WASM_NAME_SPIN=containerd-shim-spin-v2")
	requireNotTakenForShim(t, ran)
}

// On RHEL and similar systems, sudo does not look in /usr/local/bin.
func TestRemoteCommandsNameTheEdgeletBinary(t *testing.T) {
	agent, ran := remoteAgentWithShim(t, "test-edgelet-binary-path")
	require.NoError(t, agent.PrepareWasm(context.Background(), "default"))
	require.NoError(t, agent.Bootstrap())
	require.NoError(t, agent.Deprovision())
	require.NoError(t, agent.DeleteControlPlane())
	require.NoError(t, agent.Prune())
	provision, err := EdgeletProvisionCommands("https://controller.example.com", "key", "ca", true)
	require.NoError(t, err)
	for _, cmd := range provision {
		*ran = append(*ran, cmd.cmd)
	}

	calls := 0
	for _, cmd := range *ran {
		require.NotContains(t, cmd, "sudo edgelet ")
		if strings.HasPrefix(cmd, "sudo /usr/local/bin/edgelet ") {
			calls++
		}
	}
	// RuntimeClass, deprovision, controlplane delete, prune, two config, provision
	require.Equal(t, 7, calls)
}

// The scripts run with the search path that sudo gives them.
func TestScriptsFindEdgeletWithSudoPath(t *testing.T) {
	for _, script := range []string{pkg.edgeletScriptProbeEdgeletReady, pkg.edgeletScriptWaitEdgeletReady} {
		for _, root := range []bool{true, false} {
			n := newServiceNode(t, "systemctl", "pgrep")
			n.write("local/edgelet", "#!/bin/sh\necho 'edgeletDaemon: RUNNING'\necho 'runtime.engineReady: true'\n")
			// Like on RHEL, sudo drops the directory of the binary from the path
			n.write("bin/sudo", "#!/bin/sh\nPATH=$SUDO_PATH exec \"$@\"\n")
			id := "0"
			if !root {
				id = "1000"
			}
			n.write("bin/id", "#!/bin/sh\necho "+id+"\n")
			n.write("pid", "1")
			content, err := loadEdgeletScript(script)
			require.NoError(t, err)
			n.write("scripts/"+script, strings.ReplaceAll(content, "/usr/local/bin", filepath.Join(n.dir, "local")))

			sudoPath := filepath.Join(n.dir, "bin") + ":/usr/bin:/bin"
			cmd := exec.Command("sh", filepath.Join(n.dir, "scripts", script)) // #nosec G204 -- test path
			cmd.Env = []string{
				"PATH=" + sudoPath, "SUDO_PATH=" + sudoPath, "TEST_NODE=" + n.dir, "TEST_OS=linux", "TEST_INIT=systemd",
				"BACKUP_DIR=" + filepath.Join(n.dir, "backup"), "EDGELET_READY_TIMEOUT=1", "EDGELET_API_SOCKET_TIMEOUT=0",
			}
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s root=%v: %s", script, root, out)
		}
	}
}

// "sudo potctl" on RHEL and similar systems has a search path without the
// directory of the wrapper. On a desktop, the wrapper is in another directory.
func TestLocalContainerCommandsFindTheWrapper(t *testing.T) {
	for hostOS, want := range map[string]bool{"linux": true, "darwin": false} {
		agent := &LocalEdgelet{cfg: EdgeletInstallConfig{HostOS: hostOS, DeploymentType: "container", ContainerEngine: "docker"}}
		cmd := agent.edgeletCommand("edgelet system prune", "")
		require.Equal(t, want, strings.HasSuffix(cmd, ` PATH="$PATH:/usr/local/bin" edgelet system prune`), cmd)
		require.NotContains(t, cmd, "sudo")
	}
}
