package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// runReplaceScript runs replace_staged_edgelet_binary with fake binaries and
// service helpers, and returns the steps in order.
func runReplaceScript(t *testing.T, installedHandover, stagedHandover, oneService bool) string {
	t.Helper()
	embedLib, err := loadEdgeletScript("lib/embed.sh")
	require.NoError(t, err)

	dir := t.TempDir()
	lib := filepath.Join(dir, "embed.sh")
	require.NoError(t, os.WriteFile(lib, []byte(embedLib), 0o600))
	fakeBinary := func(name, hash string, handover bool) string {
		line := ""
		if handover {
			line = "echo '  workload handover: yes'\n"
		}
		path := filepath.Join(dir, name)
		body := "#!/bin/sh\n[ \"$1\" = version ] || { echo drain; exit 0; }\necho '  embed hash: " + hash + "'\n" + line
		require.NoError(t, os.WriteFile(path, []byte(body), 0o700)) // #nosec G306 -- the test runs it
		return path
	}
	installed := fakeBinary("installed", "aaaa", installedHandover)
	staged := fakeBinary("staged", "bbbb", stagedHandover)

	probe := "return 1"
	if oneService {
		probe = "return 0"
	}
	script := `set -e
. "` + lib + `"
info() { :; }
die() { echo "die: $1"; exit 1; }
maybe_sudo() { case "$*" in *hand-over*) echo "marker: $1" ;; esac; }
daemon_runs_containerd() { ` + probe + `; }
stop_edgelet_service() { echo stop-daemon; }
stop_edgelet_containerd_unit() { echo stop-containerd; }
install_binary_file() { echo install; }
write_restart_data_plane_marker() { echo "restart: $1"; }
OS=linux INIT=systemd CONTAINER_ENGINE=edgelet BINARY_PATH="` + installed + `" EDGELET_DATA_DIR="` + dir + `"
replace_staged_edgelet_binary "` + staged + `"
`
	out, err := exec.Command("sh", "-c", script).CombinedOutput() // #nosec G204 -- fixed script with test paths
	require.NoError(t, err, string(out))
	return strings.Join(strings.Fields(strings.ReplaceAll(string(out), ": ", ":")), " ")
}

func TestReplaceBinaryHandsMicroservicesOver(t *testing.T) {
	const drain = "drain stop-containerd install restart:true"
	require.Equal(t, "marker:sh stop-containerd marker:rm install restart:true", runReplaceScript(t, true, true, false))
	require.Equal(t, "marker:sh stop-daemon stop-containerd marker:rm install restart:true", runReplaceScript(t, true, true, true))
	// Both versions must support it, for an upgrade and for a rollback
	require.Equal(t, drain, runReplaceScript(t, false, true, false))
	require.Equal(t, drain, runReplaceScript(t, true, false, false))
}

// Edgelet keeps the line that matches ^GITHUB_REPO= when it replaces install.sh.
func TestPinInstallRepo(t *testing.T) {
	common, err := loadEdgeletScript("lib/common.sh")
	require.NoError(t, err)
	install, err := loadEdgeletScript(pkg.edgeletScriptInstall)
	require.NoError(t, err)

	dir := t.TempDir()
	lib := filepath.Join(dir, "common.sh")
	script := filepath.Join(dir, "install.sh")
	require.NoError(t, os.WriteFile(lib, []byte(common), 0o600))
	require.NoError(t, os.WriteFile(script, []byte(install), 0o600))

	cmd := exec.Command("sh", "-c", `. "$1"; maybe_sudo() { "$@"; }; pin_install_repo "$2" example/edgelet`, "sh", lib, script) // #nosec G204 -- test paths
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	pinned, err := os.ReadFile(script) // #nosec G304 -- test path
	require.NoError(t, err)
	line := `GITHUB_REPO="${EDGELET_GITHUB_REPO:-example/edgelet}"`
	require.Equal(t, strings.Replace(install, "\n", "\n"+line+"\n", 1), string(pinned))
}

func TestDaemonOwnsContainerdWithoutServiceSplit(t *testing.T) {
	service, err := loadEdgeletScript("lib/service.sh")
	require.NoError(t, err)
	lib := filepath.Join(t.TempDir(), "service.sh")
	require.NoError(t, os.WriteFile(lib, []byte(service), 0o600))

	script := `. "$1"
info() { :; }
maybe_sudo() { echo "$*"; }
consume_containerd_restarted_marker() { return 1; }
consume_restart_data_plane_marker() { return 0; }
INIT_SYSTEM=procd restart_edgelet_services edgelet`
	out, err := exec.Command("sh", "-c", script, "sh", lib).CombinedOutput() // #nosec G204 -- fixed script with a test path
	require.NoError(t, err, string(out))
	require.Equal(t, "/etc/init.d/edgelet restart\n", string(out))
}

func TestUninstallWaitsForMicroservices(t *testing.T) {
	uninstall, err := loadEdgeletScript(pkg.edgeletScriptUninstall)
	require.NoError(t, err)

	body := uninstall[strings.Index(uninstall, "stop_openrc() {"):]
	wait := strings.Index(body, "wait_data_plane_stopped")
	remove := strings.Index(body, "rm -f /etc/init.d/edgelet")
	require.Positive(t, wait)
	require.Less(t, wait, remove)

	request := strings.Index(uninstall, "echo requested > /run/edgelet/drain-on-stop")
	require.Positive(t, request)
	require.Less(t, request, strings.LastIndex(uninstall, "\nremove_init_service\n"))
}
