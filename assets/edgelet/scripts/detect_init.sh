#!/bin/sh
# Detect host OS, arch, and init system for edgelet install layers.
set -e

detect_os() {
	case "$(uname -s)" in
		Linux) EDGELET_OS=linux ;;
		Darwin) EDGELET_OS=darwin ;;
		CYGWIN*|MINGW*|MSYS*) EDGELET_OS=windows ;;
		*)
			echo "Error: unsupported operating system: $(uname -s)"
			exit 1
			;;
	esac
	export EDGELET_OS
}

detect_arch() {
	if [ -n "${EDGELET_ARCH:-}" ] && [ "$EDGELET_ARCH" != "auto" ]; then
		export EDGELET_ARCH
		return
	fi

	machine="$(uname -m)"
	case "$machine" in
		x86_64|amd64) EDGELET_ARCH=amd64 ;;
		aarch64|arm64) EDGELET_ARCH=arm64 ;;
		armv7l|armv6l|arm) EDGELET_ARCH=arm ;;
		riscv64) EDGELET_ARCH=riscv64 ;;
		*)
			echo "Error: unsupported architecture: $machine"
			exit 1
			;;
	esac
	export EDGELET_ARCH
}

# From here to detect_init_system: a copy of scripts/lib/init-detect.sh in the
# edgelet repository. uninstall.sh has the same copy. Keep them in step.

# command_line PID prints the arguments of a process, one space after each.
command_line() { tr '\0' ' ' 2>/dev/null <"/proc/$1/cmdline"; }

# host_process PID NAME: the process has this name and is not in a container.
# A microservice can bring its own supervisor, for example s6.
host_process() {
    [ "$(cat "/proc/$1/comm" 2>/dev/null)" = "$2" ] || return 1
    [ "$(readlink "/proc/$1/ns/mnt" 2>/dev/null)" = "$(readlink /proc/self/ns/mnt 2>/dev/null)" ]
}

# process_named NAME prints the first host process with this name.
process_named() {
    for _proc in /proc/[0-9]*; do
        if host_process "${_proc#/proc/}" "$1"; then
            echo "${_proc#/proc/}"
            return 0
        fi
    done
    return 1
}

# running_init prints the init system that runs, or nothing when none is known.
running_init() {
    _first=$(cat /proc/1/comm 2>/dev/null || true)
    _exe=$(readlink /proc/1/exe 2>/dev/null || true)
    if [ -d /run/systemd/system ]; then
        echo "systemd"
    elif [ "$_first" = procd ]; then
        echo "procd"
    elif [ -d /run/openrc ]; then
        echo "openrc"
    elif process_named s6-svscan >/dev/null; then
        echo "s6"
    elif [ "$_first" = runit ] || process_named runsvdir >/dev/null; then
        echo "runit"
    elif [ "$_first" = init ] && [ -x /sbin/initctl ] && /sbin/initctl version 2>/dev/null | grep -q upstart; then
        echo "upstart"
    elif [ -d /etc/init.d ]; then
        case "${_exe}:$(command_line 1 || true)" in
            */busybox*:*init*) echo "busybox" ;;
            *) [ "$_first" != init ] || echo "sysvinit" ;;
        esac
    fi
}

# installed_init goes by the installed tools. It is for hosts whose init system
# does not run yet, for example a disk image that is being built.
installed_init() {
    if command -v systemctl >/dev/null 2>&1 && [ -d /etc/systemd/system ]; then
        echo "systemd"
    elif [ -x /sbin/procd ] && [ -f /etc/rc.common ]; then
        echo "procd"
    elif [ -x /sbin/openrc-run ]; then
        echo "openrc"
    elif command -v initctl >/dev/null 2>&1 && [ -d /etc/init ]; then
        echo "upstart"
    elif command -v runsvdir >/dev/null 2>&1; then
        echo "runit"
    elif command -v s6-svscan >/dev/null 2>&1; then
        echo "s6"
    elif [ -f /etc/inittab ] || command -v update-rc.d >/dev/null 2>&1 || command -v chkconfig >/dev/null 2>&1; then
        echo "sysvinit"
    else
        echo "unknown"
    fi
}

detect_init() {
    _running=$(running_init)
    if [ -n "$_running" ]; then
        echo "$_running"
    else
        installed_init
    fi
}

detect_init_system() {
	case "$EDGELET_OS" in
		linux) INIT_SYSTEM=$(set +x; detect_init) ;;
		darwin) INIT_SYSTEM=launchd ;;
		windows) INIT_SYSTEM=windows ;;
		*) INIT_SYSTEM=unknown ;;
	esac
	export INIT_SYSTEM
}

init() {
	detect_os
	detect_arch
	detect_init_system
	echo "# Detected edgelet host: os=$EDGELET_OS arch=$EDGELET_ARCH init=$INIT_SYSTEM"
}

if [ "${BASH_SOURCE:-$0}" = "$0" ] && [ -z "${EDGELET_DETECT_SOURCED:-}" ]; then
	init
fi
