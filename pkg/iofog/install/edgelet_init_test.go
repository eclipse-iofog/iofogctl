package install

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func embeddedScript(t *testing.T, name string) string {
	t.Helper()
	script, err := loadEdgeletScript(name)
	require.NoError(t, err)
	return script
}

// uninstall.sh runs alone on the node, so it has its own copy of the functions.
func TestUninstallHasTheSameServiceFunctions(t *testing.T) {
	uninstall := embeddedScript(t, "uninstall.sh")
	_, detect, _ := strings.Cut(embeddedScript(t, "detect_init.sh"), "Keep them in step.\n\n")
	detect, _, found := strings.Cut(detect, "\ndetect_init_system() {")
	require.True(t, found)
	require.Contains(t, uninstall, detect)
	_, service, found := strings.Cut(embeddedScript(t, "lib/init-service.sh"), "\n\n")
	require.True(t, found)
	require.Contains(t, uninstall, service)
}

func requireProc(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc")
	}
}

// The init system that runs counts, not one that is only installed.
func TestDetectInitSystem(t *testing.T) {
	const comm, cmdline = "proc/1/comm", "proc/1/cmdline"
	for name, tt := range map[string]struct {
		files map[string]string
		exe   string
		want  string
	}{
		"systemd":                   {map[string]string{comm: "systemd", "run/systemd/system/x": ""}, "", "systemd"},
		"systemd only installed":    {map[string]string{comm: "runit", "etc/systemd/system/x": "", "bin/systemctl": ""}, "", "runit"},
		"procd":                     {map[string]string{comm: "procd", "etc/init.d/x": ""}, "", "procd"},
		"openrc":                    {map[string]string{comm: "init", "run/openrc/x": "", "etc/init.d/x": ""}, "/bin/busybox", "openrc"},
		"s6":                        {map[string]string{comm: "s6-svscan"}, "", "s6"},
		"runit under another init":  {map[string]string{comm: "init", "proc/7/comm": "runsvdir", "etc/init.d/x": ""}, "", "runit"},
		"busybox":                   {map[string]string{comm: "init", cmdline: "init\x00", "etc/init.d/x": ""}, "/bin/busybox", "busybox"},
		"sysvinit":                  {map[string]string{comm: "init", cmdline: "init [2]\x00", "etc/init.d/x": ""}, "/sbin/init", "sysvinit"},
		"nothing runs, s6 on disk":  {map[string]string{comm: "sh", "bin/s6-svscan": ""}, "", "s6"},
		"nothing runs, none at all": {map[string]string{comm: "sh"}, "", "unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, content string) {
				require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700))
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o700)) // #nosec G306 -- some of the files are programs
			}
			for file, content := range tt.files {
				write(file, content)
			}
			if tt.exe != "" {
				require.NoError(t, os.Symlink(tt.exe, filepath.Join(dir, "proc/1/exe")))
			}
			for _, tool := range []string{"sh", "cat", "readlink", "tr", "grep", "uname"} {
				path, err := exec.LookPath(tool)
				require.NoError(t, err)
				require.NoError(t, os.MkdirAll(filepath.Join(dir, "bin"), 0o700))
				require.NoError(t, os.Symlink(path, filepath.Join(dir, "bin", tool)))
			}
			script := embeddedScript(t, "detect_init.sh")
			for _, path := range []string{"/proc/", "/run/", "/etc/", "/sbin/"} {
				script = strings.ReplaceAll(script, path, dir+path)
			}
			cmd := exec.Command(filepath.Join(dir, "bin/sh"), "-c", script+"\nEDGELET_OS=linux detect_init_system; echo \"$INIT_SYSTEM\"", "sh") // #nosec G204 -- fixed script
			cmd.Env = []string{"PATH=" + filepath.Join(dir, "bin"), "EDGELET_DETECT_SOURCED=1"}
			out, err := cmd.Output()
			require.NoError(t, err)
			require.Equal(t, tt.want+"\n", string(out))
		})
	}
}

func TestRemoteInstallCommand(t *testing.T) {
	dir := t.TempDir()
	src, dest := filepath.Join(dir, "src"), filepath.Join(dir, "dest")
	require.NoError(t, os.WriteFile(src, []byte("new"), 0o600))
	require.NoError(t, os.WriteFile(dest, []byte("old"), 0o600))
	cmd := exec.Command("sh", "-c", `sudo() { "$@"; }; `+remoteInstallCommand("750", src, dest)) // #nosec G204 -- test paths
	require.NoError(t, cmd.Run())
	content, err := os.ReadFile(dest) // #nosec G304 -- test path
	require.NoError(t, err)
	require.Equal(t, "new", string(content))
	info, err := os.Stat(dest)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o750), info.Mode())
	require.NoFileExists(t, dest+".new")
}

// supervisorCommands record the calls. The first scan of a supervisor and a
// start of its service run Edgelet.
const supervisorCommands = `#!/bin/sh
echo "${0##*/} $*" | sed "s|$TEST_NODE||g" >> "$TEST_NODE/calls"
case "$*" in
	*exit*|*stop*|*" -d "*) rm -f "$TEST_NODE/running-edgelet" ;;
	*) touch "$TEST_NODE/running-edgelet" ;;
esac
`

func (n layoutNode) supervisor() {
	for _, name := range []string{"sv", "s6-svc", "s6-svscanctl"} {
		n.write("bin/"+name, supervisorCommands)
	}
	for _, dir := range []string{"etc/service", "run/service"} {
		require.NoError(n.t, os.MkdirAll(n.path(dir), 0o700))
	}
}

func TestDeployOnS6(t *testing.T) {
	n := newLayoutNode(t, "s6", "edgelet")
	n.supervisor()
	// Earlier releases wrote the service to a directory that s6 does not serve
	n.write("etc/s6/edgelet/run", "")
	boot := "etc/s6-linux-init/current/run-image/service"
	require.NoError(t, os.MkdirAll(n.path(boot), 0o700))
	require.Equal(t, "s6-svscanctl -a /run/service", n.deploy("v1.2.0"))
	for _, name := range []string{"run/service/edgelet/", boot + "/edgelet/"} {
		require.Contains(t, n.read(name+"run"), "edgelet daemon")
		require.Contains(t, n.read(name+"finish"), "edgelet-shutdown")
	}
	require.NoDirExists(t, n.path("etc/s6/edgelet"))

	require.NoError(t, os.MkdirAll(n.path("run/service/edgelet/supervise"), 0o700))
	stop := "s6-svc -wD -T 120000 -d /run/service/edgelet"
	require.Equal(t, stop+" "+stop+" s6-svc -u /run/service/edgelet", n.deploy("v1.2.1", "--upgrade"))
}

func TestDeployOnRunit(t *testing.T) {
	n := newLayoutNode(t, "runit", "edgelet")
	n.supervisor()
	n.write("running-edgelet", "") // runsvdir starts a new service by itself
	require.Empty(t, n.deploy("v1.2.0"))
	target, err := os.Readlink(n.path("etc/service/edgelet"))
	require.NoError(t, err)
	require.Equal(t, n.path("etc/runit/edgelet"), target)
	require.FileExists(t, n.path("etc/runit/edgelet/control/t"))

	require.NoError(t, os.MkdirAll(n.path("etc/runit/edgelet/supervise"), 0o700))
	require.Equal(t, "sv -w 120 stop /etc/service/edgelet sv -w 120 restart /etc/service/edgelet", n.deploy("v1.1.5", "--upgrade"))
	require.NoFileExists(t, n.path("etc/runit/edgelet/control/t"))
}

const sysvDaemon = `#!/bin/sh
case "$1" in
	version) echo "edgelet %s (build: today, commit: abc)"; echo '  workload handover: yes' ;;
	daemon) trap 'exit 0' TERM; while :; do sleep 0.1; done ;;
	shutdown) exit 1 ;; # the script then has to signal the daemon
esac
`

func (n layoutNode) daemon() int {
	data, _ := os.ReadFile(n.path("var/run/edgelet-daemon.pid"))
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return pid
}

// waitDaemon waits for a daemon with another process ID than the old one.
func (n layoutNode) waitDaemon(service string, old int) int {
	n.t.Helper()
	require.Eventually(n.t, func() bool {
		return n.daemon() > 1 && n.daemon() != old && exec.Command(n.path(service), "status").Run() == nil // #nosec G204 -- test path
	}, 10*time.Second, 50*time.Millisecond)
	return n.daemon()
}

// The deployed script starts Edgelet again after a crash. A stop ends it.
func TestDeployOnSysvAndBusyBox(t *testing.T) {
	requireProc(t)
	for _, tt := range []struct{ initSystem, service, version string }{
		{"sysvinit", "etc/init.d/edgelet", "v1.2.1"},
		{"busybox", "etc/init.d/S99edgelet", "v1.2.1"},
		{"sysvinit", "etc/init.d/edgelet", "v1.2.0"}, // the version on the node
		{"busybox", "etc/init.d/S99edgelet", "v1.2.0"},
	} {
		t.Run(tt.initSystem+" "+tt.version, func(t *testing.T) {
			initSystem, service := tt.initSystem, tt.service
			n := newLayoutNode(t, initSystem, "edgelet")
			n.write("running-edgelet", "")
			for _, name := range []string{"update-rc.d", "chkconfig"} {
				n.write("bin/"+name, "#!/bin/sh\necho \"${0##*/} $*\" >> \"$TEST_NODE/calls\"\n")
			}
			old := "#!/bin/sh\n[ ! -f \"$TEST_NODE/old\" ] || echo \"old $1\" >> \"$TEST_NODE/calls\"\nrm -f \"$TEST_NODE/old\"\n"
			n.write("old", "")
			n.write("etc/init.d/edgelet", old)
			n.write("var/run/edgelet.pid", "1")
			n.write("usr/local/bin/edgelet", fmt.Sprintf(sysvDaemon, "v1.2.0"))
			n.write("var/backups/edgelet/install-receipt", "installed_version=v1.2.0\ncontainer_engine=edgelet\n")
			t.Cleanup(func() { _ = exec.Command(n.path(service), "stop").Run() }) // #nosec G204 -- test path

			n.write("new-binary", fmt.Sprintf(sysvDaemon, tt.version))
			for _, step := range [][]string{
				{"install.sh", "--version=" + tt.version, "--bin-path=" + n.path("new-binary"), "--skip-config", "--skip-start"},
				{"install_init_units.sh"}, {"start_edgelet.sh", "--no-wait"},
			} {
				out, err := n.script(step[0], step[1:]...)
				require.NoError(t, err, out)
			}
			if initSystem == "sysvinit" {
				require.Equal(t, "old stop update-rc.d edgelet defaults", n.calls())
			} else {
				require.Equal(t, "old stop", n.calls())
				require.NoFileExists(t, n.path("etc/init.d/edgelet"))
			}
			require.NoFileExists(t, n.path("var/run/edgelet.pid"))

			first := n.waitDaemon(service, 0)
			require.NoError(t, syscall.Kill(first, syscall.SIGKILL))
			second := n.waitDaemon(service, first)
			require.NoError(t, exec.Command(n.path(service), "stop").Run()) // #nosec G204 -- test path
			// A process that nobody has waited for has no command line
			line, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", second))
			require.Empty(t, line)
			require.Error(t, exec.Command(n.path(service), "status").Run()) // #nosec G204 -- test path
		})
	}
}

func TestDeployFailsWhenEdgeletDoesNotRun(t *testing.T) {
	n := newLayoutNode(t, "systemd", "edgelet")
	n.write("bin/systemctl", "#!/bin/sh\n")
	n.write("bin/sleep", "#!/bin/sh\n")
	n.write("var/backups/edgelet/pending-install-receipt", "installed_version=v2\n")
	out, err := n.script("start_edgelet.sh", "--no-wait")
	require.Error(t, err)
	require.Contains(t, out, "Edgelet does not run")
	require.NoFileExists(t, n.path("var/backups/edgelet/install-receipt"))
}

func TestInstallNeedsInitSystemAndDisk(t *testing.T) {
	for name, tt := range map[string]struct {
		initSystem string
		installed  bool
		wantErr    string
	}{
		"unknown init system": {"unknown", false, "No supported init system found"},
		"new OpenWrt node":    {"procd", false, "is in memory"},
		"OpenWrt upgrade":     {"procd", true, ""},
		"systemd":             {"systemd", false, ""},
	} {
		t.Run(name, func(t *testing.T) {
			n := newLayoutNode(t, tt.initSystem, "edgelet")
			n.write("proc/mounts", "/dev/sda1 / ext4 rw 0 0\ntmpfs "+n.path("var")+" tmpfs rw 0 0\n/dev/sdb1 "+n.path("var/lib/edgelet-other")+" ext4 rw 0 0\n")
			require.NoError(t, os.MkdirAll(n.path("var"), 0o700))
			n.binary("v1.2.0")
			if tt.installed {
				n.write("usr/local/bin/edgelet", n.read("new-binary"))
			}
			out, err := n.script("install.sh", "--version=v1.2.1", "--bin-path="+n.path("new-binary"), "--skip-config", "--skip-start")
			if tt.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, out, tt.wantErr)
				return
			}
			require.NoError(t, err, out)
			require.Contains(t, out, "is in memory. Its database")
		})
	}
}

func checksum(content, name string) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(content)), name)
}

// runWithRelease runs install.sh against a release that a stub of curl serves.
func (n layoutNode) runWithRelease(tag, sums string, args ...string) (string, error) {
	n.t.Helper()
	n.write("release/latest", `  "tag_name": "`+tag+`",`)
	n.write("release/binary", "#!/bin/sh\n# downloaded\n")
	n.write("release/SHA256SUMS", sums)
	n.write("bin/curl", `#!/bin/sh
for arg in "$@"; do
	[ "$last" != -o ] || out=$arg
	last=$arg
done
case $last in
*/releases/latest) cat "$TEST_NODE/release/latest" ;;
*/SHA256SUMS) cp "$TEST_NODE/release/SHA256SUMS" "$out" ;;
*) cp "$TEST_NODE/release/binary" "$out" ;;
esac
`)
	return n.script("install.sh", append([]string{"--skip-config", "--skip-start"}, args...)...)
}

func TestDownloadIsChecked(t *testing.T) {
	const downloaded = "#!/bin/sh\n# downloaded\n"
	good := checksum(downloaded, "edgelet-linux-amd64")
	for name, tt := range map[string]struct {
		tag, sums string
		args      []string
		wantErr   string
	}{
		"latest release":                          {"v1.2.3", good, nil, ""},
		"wrong checksum":                          {"v1.2.3", checksum("something else", "edgelet-linux-amd64"), nil, "SHA256 mismatch"},
		"no checksum":                             {"v1.2.3", "", nil, "has no checksum for edgelet-linux-amd64"},
		"wrong checksum from the user":            {"v1.2.3", good, []string{"--expected-sha256=00"}, "SHA256 mismatch"},
		"no answer":                               {"", good, nil, "Could not look up the latest release"},
		"release of another product":              {"other-v1.0.0", good, nil, "is not an Edgelet release"},
		"release of another product, version set": {"other-v1.0.0", good, []string{"--version=v1.2.3"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			n := newLayoutNode(t, "systemd", "edgelet")
			out, err := n.runWithRelease(tt.tag, tt.sums, tt.args...)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, out, tt.wantErr)
				require.NoFileExists(t, n.path("usr/local/bin/edgelet"))
				return
			}
			require.NoError(t, err, out)
			require.Equal(t, downloaded, n.read("usr/local/bin/edgelet"))
		})
	}
}

func TestLocalBinaryIsChecked(t *testing.T) {
	for content, ok := range map[string]bool{"new": true, "other": false} {
		n := newLayoutNode(t, "systemd", "edgelet")
		n.write("new-binary", "new")
		n.write("SHA256SUMS", checksum(content, "new-binary"))
		out, err := n.runWithRelease("", "", "--version=v2", "--airgap",
			"--bin-path="+n.path("new-binary"), "--checksum-path="+n.path("SHA256SUMS"))
		require.Equal(t, ok, err == nil, out)
	}
}

// A rollback without a cached binary checks the download against the checksum
// of the binary that the node ran.
func TestRollbackDownloadIsChecked(t *testing.T) {
	const downloaded = "#!/bin/sh\n# downloaded\n"
	for name, tt := range map[string]struct {
		recorded, sums string
		ok             bool
	}{
		"recorded checksum": {downloaded, "", true},
		"another file":      {"something else", "", false},
		"nothing recorded":  {"", downloaded, true},
		"nothing recorded, wrong release checksum": {"", "something else", false},
	} {
		t.Run(name, func(t *testing.T) {
			n := newLayoutNode(t, "systemd", "edgelet")
			n.write("usr/local/bin/edgelet", "old")
			previous := "previous_version=v1\nprevious_download_url=https://example.com/v1/edgelet-linux-amd64\n"
			if tt.recorded != "" {
				previous += "previous_binary_sha256=" + strings.Fields(checksum(tt.recorded, "x"))[0] + "\n"
			}
			n.write("var/backups/edgelet/previous-release", previous)
			out, err := n.runWithRelease("", checksum(tt.sums, "edgelet-linux-amd64"), "--rollback")
			if tt.ok {
				require.NoError(t, err, out)
				require.Equal(t, downloaded, n.read("usr/local/bin/edgelet"))
			} else {
				require.Error(t, err)
				require.Contains(t, out, "SHA256 mismatch")
				require.Equal(t, "old", n.read("usr/local/bin/edgelet"))
			}
		})
	}
}
