package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const customEngineURL = "unix:///run/user/1000/docker.sock"

// engineStubs replace what needs root or a service manager. install.sh reads
// them last, in place of detect_init.sh.
const engineStubs = `
id() { echo 0; }
init() { EDGELET_OS=linux EDGELET_ARCH=amd64 INIT_SYSTEM=systemd; }
maybe_sudo() { "$@"; }
binary_path_for_os() { echo "$TEST_NODE/bin/edgelet"; }
init_platform_paths() { CONFIG_DIR="$TEST_NODE" CONFIG_FILE="$TEST_NODE/config.yaml" SHARE_DIR="$TEST_NODE/share"; }
install_dirs_for_os() { :; }
stop_edgelet_service() { :; }
stop_edgelet_containerd_unit() { echo "stop-containerd"; }
has_containerd_service() { true; }
embedded_workloads_running() { [ ! -f "$TEST_NODE/drained" ]; }
`

// engineNode is a directory that install.sh sees as an installed node.
type engineNode struct {
	t   *testing.T
	dir string
}

func newEngineNode(t *testing.T, config, receiptEngine string) engineNode {
	t.Helper()
	n := engineNode{t, t.TempDir()}
	for _, name := range edgeletScriptNames() {
		content, err := loadEdgeletScript(name)
		require.NoError(t, err)
		content = underDir(content, n.dir)
		switch name {
		case "detect_init.sh":
			content = engineStubs
		case "bundled.sh":
			content = "#!/bin/sh\n"
		case "install_init_units.sh":
			content = "#!/bin/sh\necho \"unit:$CONTAINER_ENGINE\"\n"
		case "start_edgelet.sh":
			content = "#!/bin/sh\necho \"start:$CONTAINER_ENGINE\"\n"
		}
		n.write("scripts/"+name, content)
	}
	binary := "#!/bin/sh\n[ \"$1\" = version ] || { echo drain; touch \"$TEST_NODE/drained\"; exit 0; }\necho '  embed hash: aaaa'\n"
	n.write("new-binary", binary)
	n.write("bin/edgelet", binary)
	if config != "" {
		n.write("config.yaml", config)
	}
	n.write("proc/mounts", "")
	n.write("backup/install-receipt", "installed_version=v1\ncontainer_engine="+receiptEngine+"\n")
	return n
}

func (n engineNode) write(name, content string) {
	n.t.Helper()
	path := filepath.Join(n.dir, name)
	require.NoError(n.t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(n.t, os.WriteFile(path, []byte(content), 0o700)) // #nosec G306 -- the test runs some of the files
}

func (n engineNode) read(name string) string {
	n.t.Helper()
	data, err := os.ReadFile(filepath.Join(n.dir, name))
	require.NoError(n.t, err)
	return string(data)
}

// output runs install.sh and returns what it prints.
func (n engineNode) output(args ...string) string {
	n.t.Helper()
	args = append([]string{filepath.Join(n.dir, "scripts/install.sh"), "--version=v2", "--bin-path=" + filepath.Join(n.dir, "new-binary")}, args...)
	cmd := exec.Command("sh", args...) // #nosec G204 -- test paths
	cmd.Env = append(os.Environ(), "TEST_NODE="+n.dir, "BACKUP_DIR="+filepath.Join(n.dir, "backup"), "EDGELET_DATA_DIR="+n.dir)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(n.t, err, stderr.String())
	return string(out)
}

// run returns the steps that depend on the engine.
func (n engineNode) run(args ...string) string {
	n.t.Helper()
	var steps []string
	for _, line := range strings.Split(n.output(args...), "\n") {
		if line == "drain" || line == "stop-containerd" || strings.HasPrefix(line, "unit:") || strings.HasPrefix(line, "start:") {
			steps = append(steps, line)
		}
	}
	return strings.Join(steps, " ")
}

func engineConfig(engine, url string) string {
	return "currentProfile: production\nprofiles:\n  production:\n    containerEngine: " + engine +
		"\n    containerEngineUrl: " + url + "\n    logLevel: DEBUG\n"
}

func TestUpgradeKeepsContainerEngine(t *testing.T) {
	const embedded = "drain stop-containerd unit:edgelet start:edgelet"
	tests := map[string]struct {
		config  string
		receipt string
		args    []string
		engine  string
		steps   string
	}{
		"docker":                           {engineConfig("docker", customEngineURL), "docker", nil, "docker", "unit:docker start:docker"},
		"podman":                           {engineConfig("podman", "unix:///run/podman/podman.sock"), "podman", nil, "podman", "unit:podman start:podman"},
		"embedded":                         {engineConfig("edgelet", "unix:///run/edgelet/containerd.sock"), "edgelet", nil, "edgelet", embedded},
		"engine changed after the install": {engineConfig("docker", customEngineURL), "edgelet", nil, "docker", "unit:docker start:docker"},
		"no config":                        {"", "podman", nil, "podman", "unit:podman start:podman"},
		"option names another engine":      {engineConfig("docker", customEngineURL), "docker", []string{"--container-engine=edgelet"}, "edgelet", "unit:edgelet start:edgelet"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			n := newEngineNode(t, tt.config, tt.receipt)
			require.Equal(t, tt.steps, n.run(append([]string{"--upgrade"}, tt.args...)...))
			require.Contains(t, n.read("backup/install-receipt"), "container_engine="+tt.engine+"\n")
			if tt.config != "" {
				require.Equal(t, tt.config, n.read("config.yaml"))
			}
		})
	}
}

func TestUpgradeReadsActiveProfile(t *testing.T) {
	for name, config := range map[string]string{
		"another profile first": "currentProfile: production\nprofiles:\n    default:\n        containerEngine: edgelet\n    production:\n        containerEngine: docker\n",
		"short name, comments":  "currentProfile: \"prod\" # active\nprofiles:\n  production:\n    # containerEngine: podman\n    containerEngine: 'docker'\n  development:\n    containerEngine: podman\n",
		"name last, CRLF":       "profiles:\r\n  default:\r\n    containerEngine: podman\r\n  production:\r\n    containerEngine: docker\r\ncurrentProfile: production\r\n",
		"missing profile":       "currentProfile: production\nprofiles:\n  default:\n    containerEngine: docker\n",
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, "unit:docker start:docker", newEngineNode(t, config, "edgelet").run("--upgrade"))
		})
	}
}

func TestRollbackFollowsConfiguration(t *testing.T) {
	// The receipt is older than the change to docker
	config := engineConfig("docker", customEngineURL)
	n := newEngineNode(t, config, "edgelet")
	n.run("--upgrade")
	// An earlier script recorded the engine from the receipt
	previous := n.read("backup/previous-release")
	require.Contains(t, previous, "previous_container_engine=docker\n")
	n.write("backup/previous-release", strings.Replace(previous, "previous_container_engine=docker", "previous_container_engine=edgelet", 1))
	current := engineConfig("podman", "unix:///run/podman/podman.sock")
	n.write("config.yaml", current)

	// With --force-config the current configuration stays
	require.Equal(t, "unit:podman start:podman", n.run("--rollback", "--force-config"))
	require.Equal(t, current, n.read("config.yaml"))
	require.Equal(t, "unit:docker start:docker", n.run("--rollback"))
	require.Equal(t, config, n.read("config.yaml"))
}

// With docker and podman, Edgelet v1.1.5 and earlier start whatever
// data/current points to. install.sh removes the link if it belongs to another
// version.
func TestRuntimeOfOtherVersionIsDropped(t *testing.T) {
	for name, tt := range map[string]struct {
		engine string
		hash   string // runtime of the binary that is installed
		args   []string
		kept   bool
	}{
		"rollback, docker":             {"docker", "old", []string{"--rollback"}, false},
		"rollback, podman":             {"podman", "old", []string{"--rollback"}, false},
		"rollback, same runtime":       {"docker", "new", []string{"--rollback"}, true},
		"upgrade to an older version":  {"docker", "old", []string{"--upgrade"}, false},
		"install over another version": {"docker", "old", nil, false},
		"install the same runtime":     {"docker", "new", nil, true},
		"binary without a runtime":     {"docker", "", nil, true},
		"embedded engine":              {"edgelet", "old", []string{"--upgrade"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			n := newEngineNode(t, engineConfig(tt.engine, customEngineURL), tt.engine)
			n.run("--upgrade")

			binary := "#!/bin/sh\necho '  embed hash: " + tt.hash + "'\n"
			n.write("backup/cache/edgelet-v1-linux-amd64", binary)
			n.write("new-binary", binary)
			for _, file := range []string{"edgelet", "containerd-shim-runc-v2", "aux/xtables-legacy-multi", "ip", "busybox"} {
				n.write("data/new/bin/"+file, "\x7fELF")
			}
			require.NoError(t, os.Symlink("xtables-legacy-multi", filepath.Join(n.dir, "data/new/bin/aux/iptables")))
			current := filepath.Join(n.dir, "data/current")
			require.NoError(t, os.Symlink("new", current))

			if tt.args == nil {
				// An install of the version in the receipt does nothing
				n.write("backup/install-receipt", "installed_version=v1\ncontainer_engine="+tt.engine+"\n")
			}
			n.run(tt.args...)
			_, err := os.Lstat(current)
			require.Equal(t, tt.kept, err == nil)
			require.FileExists(t, filepath.Join(n.dir, "data/new/bin/edgelet"))
		})
	}
}
