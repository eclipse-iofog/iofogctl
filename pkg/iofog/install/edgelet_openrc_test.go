package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// OpenRC reports the state of a service as text and as exit code.
func TestOpenRCServiceActive(t *testing.T) {
	service, err := loadEdgeletScript("lib/service.sh")
	require.NoError(t, err)
	service += "\nhas_containerd_service() { true; }\n"
	lib := filepath.Join(t.TempDir(), "service.sh")
	require.NoError(t, os.WriteFile(lib, []byte(service), 0o600))

	for state, code := range map[string]string{
		"started": "0", "stopped": "3", "stopping": "4", "starting": "8", "inactive": "16", "crashed": "32", "unsupervised": "64",
	} {
		for _, check := range []string{"edgelet_unit_active", "edgelet_containerd_unit_active"} {
			t.Run(state+" "+check, func(t *testing.T) {
				dir := t.TempDir()
				fake := "#!/bin/sh\n[ \"$2\" = status ] || exit 1\necho ' * status: " + state + "'\nexit " + code + "\n"
				require.NoError(t, os.WriteFile(filepath.Join(dir, "rc-service"), []byte(fake), 0o700)) // #nosec G306 -- the test runs it
				script := `. "$1"; maybe_sudo() { "$@"; }; INIT_SYSTEM=openrc; ` + check
				cmd := exec.Command("sh", "-c", script, "sh", lib) // #nosec G204 -- fixed script with a test path
				cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
				out, err := cmd.CombinedOutput()
				require.Equal(t, state == "started", err == nil, string(out))
				require.Empty(t, string(out))
			})
		}
	}
}

// The init script of a container deployment answers status like OpenRC does.
func TestOpenRCContainerStatus(t *testing.T) {
	units, err := loadEdgeletScript(pkg.edgeletScriptInstallInitUnits)
	require.NoError(t, err)
	start := strings.Index(units, "write_container_openrc_init() {")
	require.Positive(t, start)
	function := units[start:]
	function = function[:strings.Index(function, "\n}\n")+3]

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte("#!/bin/sh\ncat \"$RUNNING\"\n"), 0o700)) // #nosec G306 -- the test runs it
	initScript := filepath.Join(dir, "edgelet")
	running := filepath.Join(dir, "running")
	env := append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "RUNNING="+running)

	write := function + `
container_engine_sock_mount() { :; }
edgelet_container_volume_mounts() { :; }
prepare_edgelet_container_host_dirs() { :; }
maybe_sudo() { [ "$1" != tee ] || cat > "$OUT"; }
EDGELET_CONTAINER_NAME=edgelet OUT="$1"
write_container_openrc_init docker example/edgelet:1 UTC`
	out, err := exec.Command("sh", "-c", write, "sh", initScript).CombinedOutput() // #nosec G204 -- fixed script with a test path
	require.NoError(t, err, string(out))

	for names, code := range map[string]int{"other\nedgelet\n": 0, "": 3, "edgelet-old\n": 3} {
		require.NoError(t, os.WriteFile(running, []byte(names), 0o600))
		cmd := exec.Command("sh", initScript, "status") // #nosec G204 -- test path
		cmd.Env = env
		out, _ := cmd.CombinedOutput()
		require.Equal(t, code, cmd.ProcessState.ExitCode(), "%q: %s", names, out)
	}
}

// The engine removes a stopped container a moment later. A restart waits for it,
// because the new container has the same name.
func TestOpenRCContainerRestartWaitsForRemoval(t *testing.T) {
	units, err := loadEdgeletScript(pkg.edgeletScriptInstallInitUnits)
	require.NoError(t, err)
	function := units[strings.Index(units, "write_container_openrc_init() {"):]
	function = function[:strings.Index(function, "\n}\n")+3]

	dir := t.TempDir()
	docker := `#!/bin/sh
case "$1" in
	ps) [ -f "$STATE/removed" ] || { echo edgelet; touch "$STATE/removed"; } ;;
	run) [ -f "$STATE/removed" ] || { echo "name is in use" >&2; exit 125; }; touch "$STATE/started" ;;
esac
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte(docker), 0o700)) // #nosec G306 -- the test runs it
	initScript := filepath.Join(dir, "edgelet")
	write := function + `
container_engine_sock_mount() { :; }
edgelet_container_volume_mounts() { :; }
prepare_edgelet_container_host_dirs() { :; }
maybe_sudo() { [ "$1" != tee ] || cat > "$OUT"; }
EDGELET_CONTAINER_NAME=edgelet OUT="$1"
write_container_openrc_init docker example/edgelet:1 UTC`
	out, err := exec.Command("sh", "-c", write, "sh", initScript).CombinedOutput() // #nosec G204 -- fixed script with a test path
	require.NoError(t, err, string(out))
	require.NoError(t, os.Chmod(initScript, 0o700)) // #nosec G302 -- the test runs it

	cmd := exec.Command(initScript, "restart") // #nosec G204 -- test path
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "STATE="+dir)
	out, err = cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.FileExists(t, filepath.Join(dir, "started"))
}
