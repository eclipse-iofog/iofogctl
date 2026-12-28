package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// uninstallStubs replace what needs a service manager or real microservices.
// Microservices run while the file "running" exists, Edgelet while "daemon" does.
const uninstallStubs = `
id() { echo 0; }
OS=linux
daemon_pids() { [ ! -f "$ROOT/daemon" ] || echo 1; }
pgrep() { [ -f "$ROOT/bootstrap" ]; }
pkill() { :; }
process_named() { return 1; }
start_edgelet_service() { touch "$ROOT/started"; }
sleep() { :; }
[ -f "$ROOT/services" ] || remove_init_service() { :; }
remove_bridge() { :; }
kill() { echo "kill $1"; [ ! -f "$ROOT/killable" ] || rm -f "$ROOT/running"; }
microservice_pids() { [ ! -f "$ROOT/running" ] || echo 1; }
umount() { echo "umount $2"; [ -f "$ROOT/busy" ] || : >/proc/mounts; }
`

// uninstallNode is a directory that uninstall.sh sees as the file system of a node.
type uninstallNode struct {
	t   *testing.T
	dir string
}

func newUninstallNode(t *testing.T, files ...string) uninstallNode {
	t.Helper()
	n := uninstallNode{t, t.TempDir()}
	n.write("proc/mounts", "")
	n.write("var/lib/edgelet/volumes/data/db/file", "data")
	n.write("bin/docker", "#!/bin/sh\n[ ! -f \"$ROOT/container\" ] || rm -f \"$ROOT/container\" \"$ROOT/daemon\"\n")
	n.write("bin/podman", "#!/bin/sh\nexit 1\n")
	for _, name := range []string{"systemctl", "rc-service", "rc-update", "update-rc.d", "chkconfig", "sv", "ip"} {
		n.write("bin/"+name, "#!/bin/sh\n")
	}
	for _, name := range files {
		n.write(name, "")
	}
	return n
}

func (n uninstallNode) write(name, content string) {
	n.t.Helper()
	path := filepath.Join(n.dir, name)
	require.NoError(n.t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(n.t, os.WriteFile(path, []byte(content), 0o700)) // #nosec G306 -- some of the files are programs
}

func (n uninstallNode) exists(name string) bool {
	_, err := os.Lstat(filepath.Join(n.dir, name))
	return err == nil
}

func (n uninstallNode) hasData() bool { return n.exists("var/lib/edgelet/volumes/data/db/file") }

func (n uninstallNode) run(args ...string) (string, error) {
	n.t.Helper()
	const main = "# Nothing takes the microservices over after an uninstall"
	script := embeddedScript(n.t, "uninstall.sh")
	require.Contains(n.t, script, main)
	script = strings.Replace(script, main, uninstallStubs+main, 1)
	script = strings.Replace(script, `[ "$(id -u)" -eq 0 ]`, "true", 1)
	for _, path := range []string{
		"/etc/", "/run/", "/usr/share/edgelet", "/usr/libexec/edgelet", "/usr/local/",
		"/var/lib/", "/var/log/", "/var/backups/", "/var/service", " /service", "/proc/mounts", "/sys/fs/selinux",
	} {
		at := strings.Index(path, "/")
		script = strings.ReplaceAll(script, path, path[:at]+n.dir+path[at:])
	}
	n.write("uninstall.sh", script)
	cmd := exec.Command("sh", append([]string{filepath.Join(n.dir, "uninstall.sh")}, args...)...) // #nosec G204 -- fixed script and arguments
	cmd.Env = append(os.Environ(), "ROOT="+n.dir, "PATH="+filepath.Join(n.dir, "bin")+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestUninstallKeepsDataInUse(t *testing.T) {
	requireProc(t)
	const reaps = "#!/bin/sh\n[ \"$3\" != reap-orphans ] || rm -f \"$ROOT/running\"\n"
	const failing = "#!/bin/sh\nexit 1\n"
	for name, tt := range map[string]struct {
		binary  string
		files   []string
		mounted string // mount point on the node
		wantErr string
	}{
		"nothing runs":                  {binary: failing},
		"reaped":                        {binary: reaps, files: []string{"running"}},
		"still running":                 {binary: failing, files: []string{"running"}, wantErr: "microservices are still running"},
		"still running, binary missing": {files: []string{"running"}, wantErr: "microservices are still running"},
		"daemon still running":          {binary: failing, files: []string{"daemon"}, wantErr: "Edgelet is still running"},
		"daemon in a container":         {files: []string{"daemon", "container"}},
		"mount below the data":          {binary: failing, mounted: "/var/lib/edgelet/volumes/data/db"},
		"mount that stays":              {binary: failing, mounted: "/var/lib/edgelet/volumes/data/db", files: []string{"busy"}, wantErr: "is still mounted"},
		"mount of another product":      {binary: failing, mounted: "/var/lib/edgelet-kube/data", files: []string{"busy"}},
		"disk for the data":             {binary: failing, mounted: "/var/lib/edgelet", files: []string{"busy"}},
	} {
		t.Run(name, func(t *testing.T) {
			n := newUninstallNode(t, tt.files...)
			if tt.mounted != "" {
				n.write("proc/mounts", "/dev/sdb1 "+n.dir+tt.mounted+" ext4 rw 0 0\n")
			}
			if tt.binary != "" {
				n.write("usr/local/bin/edgelet", tt.binary)
			}
			out, err := n.run("--remove-data")
			if tt.wantErr == "" {
				require.NoError(t, err, out)
			} else {
				require.Error(t, err)
				require.Contains(t, out, tt.wantErr)
			}
			require.Equal(t, tt.wantErr != "", n.hasData(), out)
			if strings.Contains(tt.mounted, "edgelet-kube") {
				require.NotContains(t, out, "umount")
			}
		})
	}
}

// The kernel lists mounts without symbolic links.
func TestUninstallWithLinkedDataDirectory(t *testing.T) {
	requireProc(t)
	for _, busy := range []bool{false, true} {
		n := newUninstallNode(t)
		require.NoError(t, os.MkdirAll(filepath.Join(n.dir, "disk"), 0o700))
		require.NoError(t, os.Rename(filepath.Join(n.dir, "var/lib/edgelet"), filepath.Join(n.dir, "disk/edgelet")))
		require.NoError(t, os.Symlink(filepath.Join(n.dir, "disk/edgelet"), filepath.Join(n.dir, "var/lib/edgelet")))
		n.write("proc/mounts", "/dev/sdb1 "+n.dir+"/disk/edgelet/volumes/data/db ext4 rw 0 0\n")
		if busy {
			n.write("busy", "")
		}
		out, err := n.run("--remove-data")
		require.Equal(t, busy, err != nil, out)
		require.Equal(t, busy, n.exists("disk/edgelet/volumes/data/db/file"), out)
		require.Equal(t, busy, n.exists("var/lib/edgelet"), out)
	}
}

// Up to v1.2.0-rc.1, containerd runs in its own service. A drain needs its socket.
func TestUninstallKeepsSocketOfContainerdService(t *testing.T) {
	requireProc(t)
	for _, bootstrap := range []bool{true, false} {
		n := newUninstallNode(t, "run/edgelet/containerd.sock", "running")
		n.write("usr/local/bin/edgelet", "#!/bin/sh\nrm -f \"$ROOT/running\"\n")
		if bootstrap {
			n.write("bootstrap", "")
		}
		out, err := n.run()
		require.NoError(t, err, out)
		require.True(t, n.hasData())
		require.Equal(t, bootstrap, n.exists("run/edgelet/containerd.sock"))
		require.Equal(t, !bootstrap, n.exists("started"))
	}
}

func TestMicroservicePids(t *testing.T) {
	n := newUninstallNode(t)
	const socket = "\x00-address\x00/run/edgelet/containerd.sock\x00-id\x00a\x00"
	require.NoError(t, os.Mkdir(filepath.Join(n.dir, "proc/1"), 0o700)) // ended during the scan
	n.write("proc/2/cmdline", "/bin/containerd-shim-runc-v2"+socket)
	n.write("proc/3/cmdline", "grep\x00containerd-shim-runc-v2"+socket)
	n.write("proc/4/cmdline", "containerd-shim-runc-v2\x00-address\x00/run/containerd/containerd.sock\x00")
	n.write("proc/5/cmdline", "app\x00")
	n.write("proc/5/mountinfo", "1 2 0:1 / / rw - overlay overlay rw,upperdir=/var/lib/edgelet-containerd/root/1/fs\n")
	detect, _, _ := strings.Cut(embeddedScript(t, "detect_init.sh"), "\ndetect_init_system() {")
	service := strings.ReplaceAll(detect+"\n"+embeddedScript(t, "lib/init-service.sh"), "/proc/", "./proc/")
	cmd := exec.Command("sh", "-c", "set -e\n"+service+"\necho $(microservice_pids)") // #nosec G204 -- embedded script
	cmd.Dir = n.dir
	out, err := cmd.Output()
	require.NoError(t, err)
	require.Equal(t, "2 5\n", string(out))
}

// Edgelet v1.1.5 has no "reap-orphans --force".
func TestUninstallStopsMicroservicesOfOldVersion(t *testing.T) {
	requireProc(t)
	for name, tt := range map[string]struct {
		file   string
		signal bool
		done   bool
	}{
		"microservices end":        {"killable", true, true},
		"microservices do not end": {"unused", true, false},
		"containerd still runs":    {"bootstrap", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			n := newUninstallNode(t, "running", tt.file)
			n.write("usr/local/bin/edgelet", "#!/bin/sh\nexit 1\n")
			out, err := n.run("--remove-data")
			require.Equal(t, tt.signal, strings.Contains(out, "kill -TERM"), out)
			require.Equal(t, tt.done, err == nil, out)
			require.Equal(t, !tt.done, n.hasData(), out)
		})
	}
}

// An earlier release can have left the service files of another init system.
// Edgelet belongs to one of them.
func TestUninstallStopsEveryService(t *testing.T) {
	requireProc(t)
	services := []string{"etc/init.d/edgelet", "etc/init.d/S99edgelet"}
	for _, owner := range append([]string{"nothing"}, services...) {
		t.Run(filepath.Base(owner), func(t *testing.T) {
			n := newUninstallNode(t, "services", "daemon", "etc/systemd/system/edgelet.service", "etc/s6/edgelet/run", "etc/runit/edgelet/run")
			for _, name := range services {
				body := "#!/bin/sh\n"
				if name == owner {
					body += "rm -f \"$ROOT/daemon\"\n"
				}
				n.write(name, body)
			}
			out, err := n.run("--remove-data")
			if owner == "nothing" {
				require.Error(t, err)
				require.Contains(t, out, "Edgelet is still running")
				require.True(t, n.hasData())
				return
			}
			require.NoError(t, err, out)
			require.False(t, n.hasData())
			for _, name := range append([]string{"etc/systemd/system/edgelet.service", "etc/s6/edgelet", "etc/runit/edgelet"}, services...) {
				require.False(t, n.exists(name), name)
			}
		})
	}
}

// hostEngineStub is docker or podman with one microservice, ms1, while the file named
// after the engine exists. "rm" has no effect while the file "stuck" exists.
const hostEngineStub = `#!/bin/sh
name=${0##*/}
[ "$1" != --host ] || shift 2
echo "$name $*" >>"$ROOT/calls"
[ -f "$ROOT/$name" ] || exit 0
case "$*" in
	"ps -aq --filter label=app.kubernetes.io/managed-by=edgelet --filter label=edgelet.iofog.org/microservice-uid") echo ms1 ;;
	"rm -f ms1") [ -f "$ROOT/stuck" ] || rm -f "$ROOT/$name" ;;
esac
`

// Docker and Podman keep running when Edgelet stops, and so do its microservices.
func TestUninstallRemovesMicroservicesOfHostEngine(t *testing.T) {
	requireProc(t)
	for _, engine := range []string{"docker", "podman"} {
		for _, files := range [][]string{{engine}, {engine, "stuck"}} {
			t.Run(strings.Join(files, " "), func(t *testing.T) {
				n := newUninstallNode(t, files...)
				n.write("bin/docker", hostEngineStub)
				n.write("bin/podman", hostEngineStub)
				out, err := n.run("--remove-data")
				stuck := len(files) > 1
				require.Equal(t, stuck, err != nil, out)
				require.Equal(t, stuck, n.hasData(), out)
				require.Equal(t, stuck, n.exists(engine), out)
				calls, err := os.ReadFile(filepath.Join(n.dir, "calls"))
				require.NoError(t, err)
				require.Contains(t, string(calls), engine+" stop ms1\n")
			})
		}
	}
}
