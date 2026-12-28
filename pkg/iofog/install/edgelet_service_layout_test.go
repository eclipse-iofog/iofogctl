package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var hostPath = regexp.MustCompile(`(^|[\s"'=:(-])(/(?:etc|run|var|sys/fs/cgroup|sys/fs/selinux|sys/kernel/security|sbin/apparmor_parser|usr/local|usr/share|usr/libexec|proc/mounts)(?:/|\b))`)

// underDir moves the host paths of a script to a directory.
func underDir(script, dir string) string {
	lines := strings.Split(script, "\n")
	for i, line := range lines {
		// Twice, because adjacent matches share a character
		for range 2 {
			line = hostPath.ReplaceAllStringFunc(line, func(match string) string {
				at := strings.Index(match, "/")
				if strings.HasPrefix(match[at:], dir) {
					return match
				}
				return match[:at] + dir + match[at:]
			})
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// runningService stands in for the processes of the host. Edgelet runs while the
// file exists.
func runningService(file string) string {
	return `
running_init() { echo "$INIT_SYSTEM"; }
process_named() { return 1; }
daemon_pids() { [ ! -f "` + file + `" ] || echo 1; }
`
}

// layoutCommands stand in for the service managers. They record the calls that
// change a service. Microservices stop with the service that drains them.
const layoutCommands = `#!/bin/sh
case "${0##*/}" in
	systemctl) for unit in "$@"; do :; done; action=$1 ;;
	rc-service) unit=$1 action=$2 ;;
	sudo) exec "$@" ;;
	*) exit 1 ;;
esac
state="$TEST_NODE/running-$unit"
drain() { [ -f "$TEST_NODE/stuck" ] || rm -f "$TEST_NODE/sys/fs/cgroup/k8s.io/ms/cgroup.procs"; }
stop() {
	[ -f "$state" ] || return 0
	echo "stop:$unit" >> "$TEST_NODE/calls"
	rm -f "$state"
	if [ -f "$TEST_NODE/run/edgelet/drain-on-stop" ]; then
		drain
	elif [ ! -f "$TEST_NODE/run/edgelet/hand-over" ] && [ ! -f "$TEST_NODE/running-edgelet-containerd" ]; then
		# Up to v1.2.0-rc.1, whatever runs containerd drains by default
		case "$("$TEST_NODE/usr/local/bin/edgelet" version --verbose)" in
			*v1.1.5*|*v1.2.0-rc.1*) drain ;;
		esac
	fi
}
start() {
	[ ! -f "$state" ] || return 0
	echo "start:$unit" >> "$TEST_NODE/calls"
	touch "$state"
}
case "$action" in
	start) start ;;
	stop) stop ;;
	restart) stop; start ;;
	is-active|status) [ -f "$state" ] ;;
esac
`

type layoutNode struct {
	t          *testing.T
	dir        string
	initSystem string
	engine     string
}

func newLayoutNode(t *testing.T, initSystem, engine string) layoutNode {
	t.Helper()
	n := layoutNode{t, t.TempDir(), initSystem, engine}
	for _, name := range edgeletScriptNames() {
		content, err := loadEdgeletScript(name)
		require.NoError(t, err)
		content = underDir(content, n.dir)
		switch name {
		case "detect_init.sh":
			content = "id() { echo 0; }\ninit() { EDGELET_OS=linux EDGELET_ARCH=amd64 INIT_SYSTEM=" + initSystem + "; }\n" + runningService("$TEST_NODE/running-edgelet")
		case "bundled.sh":
			content = "#!/bin/sh\n"
		}
		n.write("scripts/"+name, content)
	}
	for _, name := range []string{"systemctl", "rc-service", "rc-update", "sudo", "pgrep"} {
		n.write("bin/"+name, layoutCommands)
	}
	for _, dir := range []string{"etc/systemd/system", "etc/init.d", "run", "usr/local/bin"} {
		require.NoError(t, os.MkdirAll(filepath.Join(n.dir, dir), 0o700))
	}
	n.write("etc/edgelet/config.yaml", engineConfig(engine, ""))
	n.write("proc/mounts", "")
	return n
}

func (n layoutNode) path(name string) string { return filepath.Join(n.dir, name) }

func (n layoutNode) write(name, content string) {
	n.t.Helper()
	require.NoError(n.t, os.MkdirAll(filepath.Dir(n.path(name)), 0o700))
	require.NoError(n.t, os.WriteFile(n.path(name), []byte(content), 0o700)) // #nosec G306 -- the test runs some of the files
}

func (n layoutNode) read(name string) string {
	n.t.Helper()
	data, err := os.ReadFile(n.path(name))
	require.NoError(n.t, err)
	return string(data)
}

func (n layoutNode) script(name string, args ...string) (string, error) {
	cmd := exec.Command("sh", append([]string{n.path("scripts/" + name)}, args...)...) // #nosec G204 -- test path
	cmd.Env = append(os.Environ(), "PATH="+n.path("bin")+":"+os.Getenv("PATH"), "TEST_NODE="+n.dir, "CONTAINER_ENGINE="+n.engine)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (n layoutNode) binary(version string) {
	handover := ""
	if version != "v1.1.5" {
		handover = "echo '  workload handover: yes'\n"
	}
	n.write("new-binary", `#!/bin/sh
case "$*" in
	"version --verbose") echo "edgelet `+version+` (build: today, commit: abc)"
`+handover+` ;;
	*"runtime drain --direct")
		[ ! -f "$TEST_NODE/stuck" ] || exit 1
		echo drain >> "$TEST_NODE/calls"
		rm -f "$TEST_NODE/sys/fs/cgroup/k8s.io/ms/cgroup.procs" ;;
esac
`)
}

// deploy runs the scripts of a deploy in their order and returns the calls.
func (n layoutNode) deploy(version string, args ...string) string {
	n.t.Helper()
	_ = os.Remove(n.path("calls"))
	n.binary(version)
	args = append([]string{"--version=" + version, "--bin-path=" + n.path("new-binary"), "--skip-config", "--skip-start", "--container-engine=" + n.engine}, args...)
	for _, step := range [][]string{append([]string{"install.sh"}, args...), {"install_init_units.sh"}, {"start_edgelet.sh", "--no-wait"}} {
		out, err := n.script(step[0], step[1:]...)
		require.NoError(n.t, err, out)
	}
	require.Contains(n.t, n.read("var/backups/edgelet/install-receipt"), "installed_version="+version+"\n")
	return n.calls()
}

func (n layoutNode) calls() string {
	data, _ := os.ReadFile(n.path("calls"))
	return strings.Join(strings.Fields(string(data)), " ")
}

func (n layoutNode) startMicroservice() {
	n.write("sys/fs/cgroup/k8s.io/ms/cgroup.procs", fmt.Sprintln(os.Getpid()))
}

func (n layoutNode) requireMicroservice(running bool) {
	n.t.Helper()
	_, err := os.Stat(n.path("sys/fs/cgroup/k8s.io/ms/cgroup.procs"))
	require.Equal(n.t, running, err == nil)
}

func (n layoutNode) containerdFile() string {
	if n.initSystem == "openrc" {
		return "etc/init.d/edgelet-containerd"
	}
	return "etc/systemd/system/edgelet-containerd.service"
}

func (n layoutNode) requireServices(count int) {
	n.t.Helper()
	_, err := os.Stat(n.path(n.containerdFile()))
	require.Equal(n.t, count == 2, err == nil)
	if n.initSystem == "openrc" {
		require.Equal(n.t, count == 2, strings.Contains(n.read("etc/init.d/edgelet"), "need edgelet-containerd"))
		// Later versions prepare the cgroups themselves
		_, err = os.Stat(n.path("etc/init.d/edgelet-cgroup-prep"))
		require.Equal(n.t, count == 2, err == nil)
		first := map[int]string{1: "edgelet", 2: "edgelet-containerd"}[count]
		require.Contains(n.t, n.read("etc/init.d/"+first), "want cgroups\n")
	} else {
		_, err = os.Stat(n.path("etc/systemd/system/edgelet.service.d/edgelet.conf"))
		require.Equal(n.t, count == 2, err == nil)
	}
	// v1.1.5 does not know the option
	require.Equal(n.t, count == 1, strings.Contains(n.read("usr/libexec/edgelet/edgelet-shutdown"), "shutdown --drain"))
}

const (
	startTwo = "start:edgelet-containerd start:edgelet"
	stopTwo  = "stop:edgelet stop:edgelet-containerd"
)

func TestServiceLayoutFollowsTheVersion(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		for version, want := range map[string]struct {
			drained  bool
			upgrade  string
			rollback string
		}{
			"v1.1.5":      {true, "stop:edgelet drain stop:edgelet-containerd start:edgelet", "stop:edgelet " + startTwo},
			"v1.2.0-rc.1": {false, stopTwo + " start:edgelet", "stop:edgelet " + startTwo},
		} {
			t.Run(initSystem+" "+version, func(t *testing.T) {
				n := newLayoutNode(t, initSystem, "edgelet")
				require.Equal(t, startTwo, n.deploy(version))
				n.requireServices(2)
				n.startMicroservice()

				// The same version again
				require.Equal(t, "stop:edgelet start:edgelet", n.deploy(version))
				n.requireServices(2)
				n.requireMicroservice(true)

				require.Equal(t, want.upgrade, n.deploy("v1.2.0", "--upgrade"))
				n.requireServices(1)
				n.requireMicroservice(!want.drained)
				require.Equal(t, version+"\n", n.read("usr/share/edgelet/previous-service/version"))
				require.FileExists(t, n.path("usr/share/edgelet/previous-service"+n.dir+"/"+n.containerdFile()))

				n.startMicroservice()
				require.Equal(t, want.rollback, n.deploy(version, "--rollback"))
				n.requireServices(2)
				n.requireMicroservice(!want.drained)
			})
		}
	}
}

func TestUpgradeOfOneServiceKeepsMicroservices(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		t.Run(initSystem, func(t *testing.T) {
			n := newLayoutNode(t, initSystem, "edgelet")
			require.Equal(t, "start:edgelet", n.deploy("v1.2.0"))
			n.requireServices(1)
			n.startMicroservice()
			require.Equal(t, "stop:edgelet start:edgelet", n.deploy("v1.2.1", "--upgrade"))
			n.requireServices(1)
			n.requireMicroservice(true)

			require.Equal(t, "stop:edgelet start:edgelet", n.deploy("v1.2.2", "--upgrade", "--drain"))
			n.requireMicroservice(false)
		})
	}
}

// An upgrade that the Controller starts on a node with two services keeps them.
// The next deploy of the same version moves the node to one.
func TestSameVersionMovesToOneService(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		t.Run(initSystem, func(t *testing.T) {
			n := newLayoutNode(t, initSystem, "edgelet")
			n.deploy("v1.2.0-rc.1")
			n.startMicroservice()
			n.binary("v1.2.0")
			n.write("usr/local/bin/edgelet", n.read("new-binary"))
			n.write("var/backups/edgelet/install-receipt", "installed_version=v1.2.0\ncontainer_engine=edgelet\n")

			// A WebAssembly shim that changed restarts the service that runs containerd
			_ = os.Remove(n.path("calls"))
			out, err := n.script("restart_edgelet_containerd.sh")
			require.NoError(t, err, out)
			require.Equal(t, "stop:edgelet-containerd start:edgelet-containerd", n.calls())

			require.Equal(t, stopTwo+" start:edgelet", n.deploy("v1.2.0"))
			n.requireServices(1)
			n.requireMicroservice(true)

			_ = os.Remove(n.path("calls"))
			out, err = n.script("restart_edgelet_containerd.sh")
			require.NoError(t, err, out)
			require.Equal(t, "stop:edgelet start:edgelet", n.calls())
		})
	}
}

func TestFailedDrainReplacesNothing(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		t.Run(initSystem, func(t *testing.T) {
			n := newLayoutNode(t, initSystem, "edgelet")
			n.deploy("v1.1.5")
			n.startMicroservice()
			n.write("stuck", "")
			installed := n.read("usr/local/bin/edgelet")
			n.binary("v1.2.0")
			_ = os.Remove(n.path("calls"))
			out, err := n.script("install.sh", "--upgrade", "--version=v1.2.0", "--bin-path="+n.path("new-binary"), "--skip-config", "--skip-start")
			require.Error(t, err)
			require.Contains(t, out, "Microservices did not stop; nothing was changed.")
			// containerd and the microservices run on, and Edgelet runs again
			require.Equal(t, "stop:edgelet start:edgelet", n.calls())
			require.Equal(t, installed, n.read("usr/local/bin/edgelet"))
			n.requireServices(2)
			n.requireMicroservice(true)
		})
	}
}

// The new WebAssembly shims need a restart of containerd before the service files
// change. If Edgelet starts with the other files, microservices must survive that.
func TestDowngradeAfterRestartKeepsMicroservices(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		t.Run(initSystem, func(t *testing.T) {
			n := newLayoutNode(t, initSystem, "edgelet")
			n.deploy("v1.2.0")
			n.binary("v1.2.0-rc.1")
			n.write("usr/local/bin/edgelet", n.read("new-binary"))
			n.startMicroservice()
			_ = os.Remove(n.path("calls"))
			out, err := n.script("install_init_units.sh")
			require.NoError(t, err, out)
			require.Equal(t, "stop:edgelet", n.calls())
			n.requireServices(2)
			n.requireMicroservice(true)
		})
	}
}

// The receipt still names the earlier version when an upgrade fails after it
// replaced the binary.
func TestDeployOfEarlierVersionAfterFailedUpgrade(t *testing.T) {
	n := newLayoutNode(t, "systemd", "edgelet")
	n.deploy("v1.1.5")
	installed := n.read("usr/local/bin/edgelet")
	n.binary("v1.2.0")
	out, err := n.script("install.sh", "--upgrade", "--version=v1.2.0", "--bin-path="+n.path("new-binary"), "--skip-config", "--skip-start")
	require.NoError(t, err, out)
	require.NotEqual(t, installed, n.read("usr/local/bin/edgelet"))

	n.deploy("v1.1.5")
	require.Equal(t, installed, n.read("usr/local/bin/edgelet"))
	n.requireServices(2)
}

func TestDockerNodeHasOneService(t *testing.T) {
	for _, initSystem := range []string{"systemd", "openrc"} {
		t.Run(initSystem, func(t *testing.T) {
			n := newLayoutNode(t, initSystem, "docker")
			// Edgelet on OpenRC waits for the containerd of a second service
			n.write(n.containerdFile(), "")
			for _, step := range [][]string{{"v1.1.5"}, {"v1.2.0", "--upgrade"}, {"v1.1.5", "--rollback"}} {
				require.Contains(t, n.deploy(step[0], step[1:]...), "start:edgelet")
				require.NoFileExists(t, n.path(n.containerdFile()))
				if initSystem == "openrc" {
					require.NotContains(t, n.read("etc/init.d/edgelet"), "containerd")
					_, err := os.Stat(n.path("etc/init.d/edgelet-cgroup-prep"))
					require.Equal(t, step[0] == "v1.1.5", err == nil)
				}
			}
		})
	}
}
