package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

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
