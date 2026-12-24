package install

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// serviceCommands stand in for the service managers and engines of a node. The
// file "pid" exists while Edgelet runs. Each start writes another process ID.
// Like on a real node, start does nothing for a service that already runs.
const serviceCommands = `
name=${0##*/}
running() { [ -f "$TEST_NODE/pid" ]; }
start() { running || { echo x >> "$TEST_NODE/starts"; wc -l < "$TEST_NODE/starts" > "$TEST_NODE/pid"; }; }
stop() { rm -f "$TEST_NODE/pid"; }
service() {
	case "$1" in
		start) start ;;
		stop) stop ;;
		restart) stop; start ;;
		status|is-active) running || exit 3 ;;
	esac
}
case "$name" in
	systemctl)
		action=$1
		for unit in "$@"; do :; done
		[ "$unit" != edgelet ] || service "$action"
		;;
	rc-service) [ "$1" != edgelet ] || service "$2" ;;
	pgrep) running ;;
	pkill) stop ;;
	sudo)
		# The test reads the receipt of the node, not of this host
		[ "$1" != grep ] || { cat "$TEST_NODE/receipt" 2>/dev/null; exit; }
		AS_ROOT=1 "$@"
		;;
	edgelet) echo "daemon.version: v1" ;;
	docker|podman)
		[ -n "$AS_ROOT" ] || { echo "permission denied" >&2; exit 1; }
		echo "$*" >> "$TEST_NODE/engine-calls"
		case "$*" in
			"ps --format"*) ! running || echo edgelet ;;
			"inspect --format {{.Image}} edgelet") cat "$TEST_NODE/container-image" ;;
			"image inspect --format {{.Id}} "*) echo "id-of-$5" ;;
			"rm -f edgelet"|"stop edgelet") stop ;;
			"run "*)
				for image in "$@"; do :; done
				echo "id-of-$image" > "$TEST_NODE/container-image"
				start
				;;
		esac
		;;
esac
`

type serviceNode struct {
	t   *testing.T
	dir string
}

func newServiceNode(t *testing.T, commands ...string) serviceNode {
	t.Helper()
	n := serviceNode{t, t.TempDir()}
	for _, name := range edgeletScriptNames() {
		content, err := loadEdgeletScript(name)
		require.NoError(t, err)
		if name == pkg.edgeletScriptDetectInit {
			content = "init() { EDGELET_OS=$TEST_OS INIT_SYSTEM=$TEST_INIT; }\n"
		}
		n.write("scripts/"+name, content)
	}
	for _, name := range append(commands, "sudo") {
		n.write("bin/"+name, "#!/bin/sh"+serviceCommands)
	}
	return n
}

func (n serviceNode) write(name, content string) {
	n.t.Helper()
	path := filepath.Join(n.dir, name)
	require.NoError(n.t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(n.t, os.WriteFile(path, []byte(content), 0o700)) // #nosec G306 -- the test runs some of the files
}

func (n serviceNode) pid() string {
	data, _ := os.ReadFile(filepath.Join(n.dir, "pid"))
	return strings.TrimSpace(string(data))
}

// start runs start_edgelet.sh as root.
func (n serviceNode) start(osName, initSystem string, env ...string) {
	n.t.Helper()
	cmd := exec.Command("sh", filepath.Join(n.dir, "scripts/start_edgelet.sh"), "--no-wait") // #nosec G204 -- test path
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(n.dir, "bin")+":"+os.Getenv("PATH"), "TEST_NODE="+n.dir, "AS_ROOT=1",
		"TEST_OS="+osName, "TEST_INIT="+initSystem, "BACKUP_DIR="+filepath.Join(n.dir, "backup"), "EDGELET_SCRIPT_STAGE_DIR="+n.dir)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	require.NoError(n.t, err, string(out))
}

// query runs a command as a user who may use sudo but not the Docker socket.
func (n serviceNode) query(command string) (string, error) {
	// Only the commands of the node, not the service manager of this host
	for _, tool := range []string{"sh", "cat", "head", "sed", "awk", "tr"} {
		path, err := exec.LookPath(tool)
		require.NoError(n.t, err)
		if err := os.Symlink(path, filepath.Join(n.dir, "bin", tool)); !os.IsExist(err) {
			require.NoError(n.t, err)
		}
	}
	command = strings.ReplaceAll(command, "/usr/local/bin/", filepath.Join(n.dir, "bin")+"/")
	cmd := exec.Command("sh", "-c", command) // #nosec G204 -- the commands under test
	cmd.Env = []string{"PATH=" + filepath.Join(n.dir, "bin"), "TEST_NODE=" + n.dir}
	out, err := cmd.Output()
	return string(out), err
}

// A deploy replaces the binary or the image, so a running Edgelet must restart.
func TestDeployRestartsRunningEdgelet(t *testing.T) {
	for _, engine := range []string{"docker", "podman"} {
		for _, mode := range []string{"native", "container"} {
			for _, initSystem := range []string{"systemd", "openrc"} {
				for _, action := range []string{"", "restart", "upgrade"} {
					t.Run(strings.Join([]string{engine, mode, initSystem, action}, " "), func(t *testing.T) {
						n := newServiceNode(t, "systemctl", "rc-service", engine)
						env := []string{"CONTAINER_ENGINE=" + engine, "EDGELET_INSTALL_MODE=" + mode, "EDGELET_SERVICE_ACTION=" + action}
						n.start("linux", initSystem, env...)
						require.Equal(t, "1", n.pid())
						n.start("linux", initSystem, env...)
						require.Equal(t, "2", n.pid())
					})
				}
			}
		}
	}
}

// The daemon of macOS and the container of Docker Desktop have no service manager.
func TestDeployRestartsEdgeletOnDesktop(t *testing.T) {
	t.Run("container", func(t *testing.T) {
		n := newServiceNode(t, "docker")
		env := []string{"CONTAINER_ENGINE=docker", "EDGELET_INSTALL_MODE=container"}
		n.start("darwin", "launchd", append(env, "EDGELET_CONTAINER_IMAGE=edgelet:1")...)
		n.start("darwin", "launchd", append(env, "EDGELET_CONTAINER_IMAGE=edgelet:1")...)
		require.Equal(t, "1", n.pid())
		n.start("darwin", "launchd", append(env, "EDGELET_CONTAINER_IMAGE=edgelet:2")...)
		require.Equal(t, "2", n.pid())
		image, err := os.ReadFile(filepath.Join(n.dir, "container-image"))
		require.NoError(t, err)
		require.Equal(t, "id-of-edgelet:2\n", string(image))
	})
	t.Run("native", func(t *testing.T) {
		script, err := loadEdgeletScript(pkg.edgeletScriptStartEdgelet)
		require.NoError(t, err)
		start := strings.Index(script, "edgelet_daemon_running() {")
		end := strings.Index(script, "# start_container_linux restarts")
		require.Less(t, start, end)
		n := newServiceNode(t, "pgrep", "pkill")
		// maybe_sudo sh starts the daemon in the script
		test := `maybe_sudo() { case "$1" in sh) echo 2 > "$TEST_NODE/pid" ;; pkill) "$@" ;; esac; }
` + script[start:end] + `
EDGELET_OS=darwin
start_edgelet_daemon_desktop`
		n.write("pid", "1")
		cmd := exec.Command("sh", "-c", test) // #nosec G204 -- fixed script
		cmd.Env = append(os.Environ(), "PATH="+filepath.Join(n.dir, "bin")+":"+os.Getenv("PATH"), "TEST_NODE="+n.dir)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		require.Equal(t, "2", n.pid())
	})
}

// The SSH user often has no access to the engine without sudo.
func TestRedeployStateOfDockerAndPodmanNodes(t *testing.T) {
	const upgrade, restart = "EDGELET_SERVICE_ACTION=upgrade", "EDGELET_SERVICE_ACTION=restart"
	for name, tt := range map[string]struct {
		running bool
		receipt string
		action  string
	}{
		"new node":       {false, "", ""},
		"stopped, other": {false, "v1", upgrade},
		"uninstalled":    {false, "v1", ""},
		"stopped, same":  {false, "v2", ""},
		"other version":  {true, "v1", upgrade},
		"same version":   {true, "v2", restart},
		"no receipt":     {true, "", restart},
	} {
		for _, engine := range []string{"docker", "podman"} {
			for _, manager := range []string{"systemctl", "rc-service", "pgrep"} {
				t.Run(strings.Join([]string{name, engine, manager}, " "), func(t *testing.T) {
					if _, err := os.Stat("/etc/systemd/system"); err != nil && manager == "systemctl" {
						t.Skip("needs /etc/systemd/system")
					}
					n := newServiceNode(t, manager, engine, "edgelet")
					if name == "uninstalled" {
						require.NoError(t, os.Remove(filepath.Join(n.dir, "bin/edgelet")))
					}
					if tt.running {
						n.write("pid", "1")
					}
					if tt.receipt != "" {
						n.write("receipt", "installed_version="+tt.receipt+"\n")
					}
					cfg := EdgeletInstallConfig{ContainerEngine: engine, Version: "v2"}
					require.NoError(t, cfg.detectRedeployState(n.query, "sudo "))

					// Without sudo, this user can't ask Docker
					require.False(t, cfg.engineActive)
					env := cfg.bootstrapEnv(false)
					if tt.action == "" {
						require.NotContains(t, env, "EDGELET_SERVICE_ACTION")
					} else {
						require.Contains(t, env, tt.action)
					}
					flags, err := cfg.nativeInstallFlags()
					require.NoError(t, err)
					require.Equal(t, tt.action == upgrade, flags[0] == "--upgrade")
				})
			}
		}
	}
}

// Before the scripts are on the node, for example after a reboot has emptied
// /tmp, the state of the embedded engine must still be known.
func TestRedeployStateNeedsNoScriptOnTheNode(t *testing.T) {
	for _, engine := range []string{"edgelet", "docker", "podman"} {
		var asked []string
		cfg := EdgeletInstallConfig{ContainerEngine: engine, Version: "v2"}
		query := func(cmd string) (string, error) {
			asked = append(asked, cmd)
			return "v1", nil
		}
		require.NoError(t, cfg.detectRedeployState(query, "sudo "))
		require.True(t, cfg.needsUpgradeInstall())
		require.NotContains(t, strings.Join(asked, "\n"), EdgeletScriptStageDir)
		require.NotContains(t, asked[0], "SCRIPT_DIR")
		require.True(t, strings.HasPrefix(asked[0], "sudo sh -c "))
		require.Equal(t, engine != "podman", cfg.engineActive)
	}
}

func TestEmbeddedEngineActive(t *testing.T) {
	dir, err := os.MkdirTemp("", "sock") // a socket path must be short
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	probe, err := loadEdgeletScript(pkg.edgeletScriptProbeEdgeletActive)
	require.NoError(t, err)
	check := strings.NewReplacer("/var/run/edgelet", dir, "/run/edgelet", dir, "/var/lib/edgelet/data/current/bin", dir).Replace(probe)
	ready := func() bool { return exec.Command("sh", "-c", check, "sh", "edgelet").Run() == nil } // #nosec G204 -- fixed script with a test path

	require.False(t, ready())
	listener, err := net.Listen("unix", filepath.Join(dir, "containerd.sock"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	require.True(t, ready())
	// A socket that a stopped containerd left behind
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ctr"), []byte("#!/bin/sh\nexit 1\n"), 0o700)) // #nosec G306 -- the test runs it
	require.False(t, ready())
}

// Before an upgrade, the engine must run to be drained. A stopped engine gets
// a plain install.
func TestRedeployStateOfStoppedEngine(t *testing.T) {
	cfg := EdgeletInstallConfig{ContainerEngine: "edgelet", Version: "v2"}
	query := func(cmd string) (string, error) {
		if strings.HasPrefix(cmd, "sudo sh -c ") {
			return "", errors.New("exit 1")
		}
		return "v1", nil
	}
	require.NoError(t, cfg.detectRedeployState(query, "sudo "))
	require.False(t, cfg.engineActive)
	require.False(t, cfg.needsUpgradeInstall())

	// Docker runs, Edgelet does not. A WebAssembly install may restart Docker then.
	cfg.ContainerEngine = "docker"
	require.NoError(t, cfg.detectRedeployState(query, "sudo "))
	require.True(t, cfg.engineActive)
}

func TestDeployRestartsOnOtherServiceManagers(t *testing.T) {
	script, err := loadEdgeletScript(pkg.edgeletScriptStartEdgelet)
	require.NoError(t, err)
	start := strings.Index(script, "\nstart_native_linux() {")
	require.Positive(t, start)
	function := script[start:]
	function = function[:strings.Index(function, "\n}\n")+3]
	// s6 looks for the service directory of the node
	function = strings.ReplaceAll(function, "[ -d /var/run/s6/services/edgelet ]", "true")
	function = strings.ReplaceAll(function, "command -v s6-svc", "true")
	for initSystem, steps := range map[string]string{
		"procd":    "/etc/init.d/edgelet restart\n",
		"sysvinit": "/etc/init.d/edgelet restart\n",
		"upstart":  "initctl restart edgelet\n",
		"runit":    "sv restart edgelet\n",
		"s6":       "s6-svc -wD -T 120000 -d /var/run/s6/services/edgelet\ns6-svc -u /var/run/s6/services/edgelet\n",
	} {
		test := function + `
maybe_sudo() { echo "$*"; }
CONTAINER_ENGINE=docker INIT_SYSTEM="$1"
start_native_linux`
		out, err := exec.Command("sh", "-c", test, "sh", initSystem).CombinedOutput() // #nosec G204 -- fixed script
		require.NoError(t, err, string(out))
		require.Equal(t, steps, string(out), initSystem)
	}
}
