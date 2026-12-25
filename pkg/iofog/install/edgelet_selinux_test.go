package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// semodule and restorecon write down what they are asked to do.
const (
	fakeSemodule   = "#!/bin/sh\n[ \"$1\" != -l ] || { cat \"${0%/*}/../modules\"; exit; }\necho \"semodule $*\" >>\"${0%/*}/../selinux-steps\"\n"
	fakeRestorecon = "#!/bin/sh\necho restorecon >>\"${0%/*}/../selinux-steps\"\n"
)

func TestNewBinaryGetsSELinuxLabel(t *testing.T) {
	const binary = "#!/bin/sh\n" +
		"[ \"$1\" != version ] || { echo '  embed hash: aaaa'; exit; }\n" +
		"[ \"$1\" != selinux ] || { echo \"edgelet $*\" >>\"$TEST_NODE/selinux-steps\"; exit \"$SELINUX_EXIT\"; }\n" +
		"touch \"$TEST_NODE/drained\"\n"
	for name, tt := range map[string]struct {
		enabled bool
		modules string
		exit    string
		want    string
	}{
		"policy loaded":             {true, "container\nedgelet\n", "0", "edgelet selinux install\n"},
		"policy with a version":     {true, "edgelet 1.0\n", "0", "edgelet selinux install\n"},
		"version without a command": {true, "edgelet\n", "1", "edgelet selinux install\nrestorecon\n"},
		"policy of another product": {true, "container\nedgelet-kube\n", "0", ""},
		"no SELinux":                {false, "edgelet\n", "0", ""},
	} {
		t.Run(name, func(t *testing.T) {
			n := newEngineNode(t, engineConfig("edgelet", "unix:///run/edgelet/containerd.sock"), "edgelet")
			n.write("new-binary", binary)
			n.write("bin/semodule", fakeSemodule)
			n.write("bin/restorecon", fakeRestorecon)
			n.write("modules", tt.modules)
			if tt.enabled {
				n.write("sys/fs/selinux/enforce", "1")
			}
			t.Setenv("PATH", filepath.Join(n.dir, "bin")+":"+os.Getenv("PATH"))
			t.Setenv("SELINUX_EXIT", tt.exit)
			n.write("selinux-steps", "")
			n.run("--upgrade")
			require.Equal(t, tt.want, n.read("selinux-steps"))
		})
	}
}

func TestInstallWarnsWithoutAppArmorParser(t *testing.T) {
	for name, tt := range map[string]struct {
		engine string
		files  []string
		warns  bool
	}{
		"parser missing": {"edgelet", []string{"sys/kernel/security/apparmor/profiles"}, true},
		"parser there":   {"edgelet", []string{"sys/kernel/security/apparmor/profiles", "sbin/apparmor_parser"}, false},
		"no AppArmor":    {"edgelet", nil, false},
		"docker":         {"docker", []string{"sys/kernel/security/apparmor/profiles"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			n := newEngineNode(t, engineConfig(tt.engine, customEngineURL), tt.engine)
			for _, file := range tt.files {
				n.write(file, "")
			}
			out := n.output("--upgrade", "--skip-start")
			require.Equal(t, tt.warns, strings.Contains(out, "Install the package apparmor"), out)
		})
	}
}

func TestUninstallRemovesSELinuxPolicy(t *testing.T) {
	requireProc(t)
	for name, tt := range map[string]struct {
		modules string
		want    bool
	}{
		"policy loaded":             {"container\nedgelet\n", true},
		"policy of another product": {"edgelet-kube\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			n := newUninstallNode(t, "sys/fs/selinux/enforce")
			n.write("bin/semodule", fakeSemodule)
			n.write("modules", tt.modules)
			out, err := n.run()
			require.NoError(t, err, out)
			require.Equal(t, tt.want, n.exists("selinux-steps"), out)
		})
	}
}
