#!/bin/sh
# uninstall.sh — Edgelet uninstaller
#
# Usage:
#   sudo sh uninstall.sh [--remove-data]
#
# --remove-data  also removes config, data, runtime, logs, and backup directories

set -e

die() { echo "ERROR: $1" >&2; exit 1; }
info() { echo ">>> $1"; }

detect_os() {
    _u=$(uname -s)
    case "${_u}" in
        Linux)  echo "linux" ;;
        Darwin) echo "darwin" ;;
        MINGW*|MSYS*|CYGWIN*|Windows_NT) echo "windows" ;;
        *) die "Unsupported OS: ${_u}" ;;
    esac
}

windows_program_data_edgelet() {
    echo "${ProgramData:-/c/ProgramData}/Edgelet"
}

share_dir_for_os() {
    case "$1" in
        linux)  echo "/usr/share/edgelet" ;;
        darwin) echo "/usr/local/share/edgelet" ;;
        windows) echo "$(windows_program_data_edgelet)/scripts" ;;
        *) die "Unsupported OS: $1" ;;
    esac
}

binary_path_for_os() {
    case "$1" in
        linux|darwin) echo "/usr/local/bin/edgelet" ;;
        windows)
            _pf="${ProgramFiles:-/c/Program Files}"
            echo "${_pf}/Edgelet/edgelet.exe"
            ;;
        *) die "Unsupported OS: $1" ;;
    esac
}

# From here to the root check: copies of scripts/lib/init-detect.sh and
# scripts/lib/init-service.sh in the edgelet repository. detect_init.sh and
# lib/init-service.sh have the same copies. Keep them in step.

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

# A drain can take 90 s. The daemon then needs a moment to end.
SERVICE_STOP_WAIT=120

# supervised_dir NAME prints the directory that a supervisor such as runsvdir serves.
supervised_dir() {
    _pid=$(process_named "$1") || return 1
    for _word in $(command_line "$_pid"); do
        case "$_word" in
            /*)
                if [ "${_word##*/}" != "$1" ] && [ -d "$_word" ]; then
                    echo "$_word"
                    return 0
                fi
                ;;
        esac
    done
    # Without an argument, s6-svscan serves its working directory.
    [ "$1" = s6-svscan ] && readlink "/proc/${_pid}/cwd"
}

first_dir() {
    for _dir in "$@"; do
        if [ -d "$_dir" ]; then
            echo "$_dir"
            return 0
        fi
    done
    echo "$1"
}

runit_live() { supervised_dir runsvdir || first_dir /etc/service /var/service /service; }
s6_live() { supervised_dir s6-svscan || first_dir /run/service /run/s6/services; }

# s6-linux-init copies this directory to the live one at each boot.
S6_BOOT=/etc/s6-linux-init/current/run-image/service

# daemon_pids prints the processes of the Edgelet daemon.
daemon_pids() {
    for _proc in /proc/[0-9]*; do
        case "$(command_line "${_proc#/proc/}")" in
            edgelet\ daemon\ * | */edgelet\ daemon\ *) echo "${_proc#/proc/}" ;;
        esac
    done
}

# microservice_pids prints the processes in the containers of the embedded
# engine, and the shims that hold the containers. A container can outlive its shim.
microservice_pids() {
    for _proc in /proc/[0-9]*; do
        # A process can end during the scan.
        _line=$(command_line "${_proc#/proc/}") || continue
        # Only the program itself, not a command that names it.
        case "${_line%% *}" in containerd-shim-* | */containerd-shim-*) ;; *) continue ;; esac
        case "$_line" in *\ /run/edgelet/containerd.sock\ *) echo "${_proc#/proc/}" ;; esac
    done
    # The root file system of such a container is a snapshot of the engine.
    grep -ls '^[^ ]* [^ ]* [^ ]* [^ ]* / .*dir=/var/lib/edgelet-containerd/root/' /proc/[0-9]*/mountinfo 2>/dev/null \
        | cut -d/ -f3 || true
}

start_edgelet_service() {
    _init="${1:-$(detect_init)}"
    case "${_init}" in
        systemd) systemctl start edgelet ;;
        openrc) rc-service edgelet start ;;
        procd | sysvinit) /etc/init.d/edgelet start ;;
        busybox) /etc/init.d/S99edgelet start ;;
        upstart) initctl start edgelet ;;
        s6) s6-svc -u "$(s6_live)/edgelet" ;;
        runit) sv start "$(runit_live)/edgelet" ;;
        *) return 1 ;;
    esac
}

# stop_edgelet_service stops the service and returns when the daemon has ended.
stop_edgelet_service() {
    _init="${1:-$(detect_init)}"
    case "${_init}" in
        systemd) systemctl stop edgelet 2>/dev/null || true ;;
        openrc) rc-service edgelet stop 2>/dev/null || true ;;
        procd | sysvinit) /etc/init.d/edgelet stop 2>/dev/null || true ;;
        busybox)
            # An earlier installer used the first name.
            for _script in /etc/init.d/edgelet /etc/init.d/S99edgelet; do
                [ ! -f "$_script" ] || "$_script" stop 2>/dev/null || true
            done
            ;;
        upstart) initctl stop edgelet 2>/dev/null || true ;;
        s6) s6-svc -wD -T "${SERVICE_STOP_WAIT}000" -d "$(s6_live)/edgelet" 2>/dev/null || true ;;
        runit) sv -w "${SERVICE_STOP_WAIT}" stop "$(runit_live)/edgelet" >/dev/null 2>&1 || true ;;
        *) /usr/libexec/edgelet/edgelet-shutdown 2>/dev/null || pkill -f "/usr/local/bin/edgelet daemon" 2>/dev/null || true ;;
    esac
}

# remove_supervised DIR removes a service directory. Its supervisor can still
# write there for a moment.
remove_supervised() {
    for _try in 1 2 3 4 5 6 7 8 9 10; do
        if rm -rf "${1:?}" 2>/dev/null && [ ! -e "$1" ]; then
            return 0
        fi
        sleep 1
    done
    echo "WARNING: could not remove $1" >&2
}

remove_runit_service() {
    _live=$(runit_live)
    # The supervisor ends too, so that it no longer writes to the directory.
    sv exit "${_live}/edgelet" >/dev/null 2>&1 || true
    rm -f "${_live}/edgelet" /etc/service/edgelet /var/service/edgelet /service/edgelet
    remove_supervised /etc/runit/edgelet
}

remove_s6_service() {
    _live=$(s6_live)
    [ ! -d "${S6_BOOT}/edgelet" ] || remove_supervised "${S6_BOOT}/edgelet"
    if [ -d "${_live}/edgelet" ]; then
        # A name with a dot is no service. The scan then ends its supervisor.
        mv "${_live}/edgelet" "${_live}/.edgelet-removed"
        s6-svscanctl -an "${_live}" 2>/dev/null || true
        remove_supervised "${_live}/.edgelet-removed"
    fi
    # Earlier installers wrote the service here.
    rm -rf /etc/s6/edgelet
}

# remove_rc_links removes the start and stop links of the SysV runlevels.
remove_rc_links() {
    for _dir in /etc/rc[0-6].d /etc/rc.d/rc[0-6].d; do
        rm -f "${_dir}"/[SK][0-9][0-9]edgelet
    done
}

[ "$(id -u)" -eq 0 ] || die "Must be run as root. Try: sudo $0 $*"

OS=$(detect_os)
SHARE_DIR=$(share_dir_for_os "$OS")
BINARY_PATH=$(binary_path_for_os "$OS")

REMOVE_DATA=false
for arg in "$@"; do
    case "${arg}" in
        --remove-data) REMOVE_DATA=true ;;
        --help|-h)
            echo "Usage: $0 [--remove-data]"
            echo ""
            echo "  --remove-data   also delete config, data, and backup directories"
            exit 0 ;;
        *) die "Unknown option: ${arg}" ;;
    esac
done

stop_systemd() {
    # Also a service that waits for its next start after a crash.
    for _unit in edgelet-containerd edgelet; do
        systemctl stop "$_unit" 2>/dev/null || true
    done
    # One call per unit: systemctl disables none of them when one does not exist.
    for _unit in edgelet edgelet-containerd; do
        systemctl disable "$_unit" 2>/dev/null || true
    done
    rm -f /etc/systemd/system/edgelet.service
    rm -f /etc/systemd/system/edgelet-containerd.service
    rm -rf /etc/systemd/system/edgelet.service.d
    systemctl daemon-reload 2>/dev/null || true
    info "systemd service removed."
}

stop_procd() {
    /etc/init.d/edgelet stop 2>/dev/null || true
    /etc/init.d/edgelet disable 2>/dev/null || true
    rm -f /etc/init.d/edgelet
    info "procd init script removed."
}

# The service file of an earlier version returns while the data plane is still
# stopping microservices. Their files must stay until it has ended.
wait_data_plane_stopped() {
    _limit="${EDGELET_CONTAINERD_STOP_SEC:-120}"
    _elapsed=0
    while pgrep -f '[e]dgelet runtime-bootstrap' >/dev/null 2>&1; do
        if [ "${_elapsed}" -ge "${_limit}" ]; then
            echo "WARNING: edgelet-containerd is still running after ${_limit}s; microservices may still run." >&2
            return 0
        fi
        [ "${_elapsed}" -gt 0 ] || info "Waiting for microservices to stop (up to ${_limit}s)"
        sleep 2
        _elapsed=$(( _elapsed + 2 ))
    done
}

stop_openrc() {
    rc-service edgelet-containerd stop 2>/dev/null || true
    rc-service edgelet stop 2>/dev/null || true
    wait_data_plane_stopped
    rc-update del edgelet-containerd default 2>/dev/null || true
    rc-update del edgelet default 2>/dev/null || true
    rc-update del edgelet-cgroup-prep sysinit 2>/dev/null || true
    rm -f /etc/init.d/edgelet /etc/init.d/edgelet-containerd /etc/init.d/edgelet-cgroup-prep
    info "OpenRC service removed."
}

stop_sysvinit() {
    for _script in /etc/init.d/edgelet /etc/init.d/S99edgelet; do
        [ ! -f "$_script" ] || "$_script" stop 2>/dev/null || true
    done
    update-rc.d -f edgelet remove 2>/dev/null || true
    chkconfig --del edgelet 2>/dev/null || true
    remove_rc_links
    rm -f /etc/init.d/edgelet /etc/init.d/S99edgelet
    info "Init script removed."
}

stop_upstart() {
    initctl stop edgelet 2>/dev/null || true
    rm -f /etc/init/edgelet.conf
    initctl reload-configuration 2>/dev/null || true
    info "Upstart service removed."
}

stop_s6() {
    stop_edgelet_service s6
    remove_s6_service
    info "s6 service removed."
}

stop_runit() {
    stop_edgelet_service runit
    remove_runit_service
    info "runit service removed."
}

stop_fallback() {
    pkill -f "/usr/local/bin/edgelet daemon" 2>/dev/null || true
    pkill -f "edgelet daemon" 2>/dev/null || true
    info "Background edgelet processes stopped (if any)."
}

# edgelet_mounts prints the mounts below the directories of Edgelet, the
# deepest first. A disk mounted at such a directory is not one of them.
edgelet_mounts() {
    for _dir in /run/edgelet /var/lib/edgelet /var/lib/edgelet-containerd; do
        # The kernel lists mounts without symbolic links.
        _real=$(cd -P "$_dir" 2>/dev/null && pwd -P) || continue
        awk -v dir="${_real}/" 'index($2, dir) == 1 { print $2 }' /proc/mounts
    done | sort -r
}

lazy_umount_edgelet() {
    edgelet_mounts | while read -r _mount; do
        umount -l "$_mount" 2>/dev/null || true
    done
}

# remove_data_dir DIR removes a directory. The mount point of a disk stays, empty.
remove_data_dir() {
    _real=$(cd -P "$1" 2>/dev/null && pwd -P) || return 0
    [ "$_real" != / ] || die "$1 is a link to /"
    rm -rf "${_real:?}" 2>/dev/null || true
    if [ -n "$(ls -A "$_real" 2>/dev/null)" ]; then
        rm -rf "${_real:?}"
    fi
    if [ -L "$1" ]; then rm -f "$1"; fi
}

remove_init_service() {
    # The service files say more than the init system. There can be several: an
    # earlier installer can have chosen another init system.
    _found=false
    if [ -f /etc/systemd/system/edgelet.service ]; then
        _found=true
        stop_systemd
    fi
    if [ -f /etc/init.d/edgelet ] && [ -x /sbin/procd ]; then
        _found=true
        stop_procd
    elif [ -f /etc/init.d/edgelet ] && command -v openrc >/dev/null 2>&1; then
        _found=true
        stop_openrc
    fi
    if [ -f /etc/init.d/edgelet ] || [ -f /etc/init.d/S99edgelet ]; then
        _found=true
        stop_sysvinit
    fi
    if [ -f /etc/init/edgelet.conf ]; then
        _found=true
        stop_upstart
    fi
    if [ -d /etc/runit/edgelet ]; then
        _found=true
        stop_runit
    fi
    if [ -d "$(s6_live)/edgelet" ] || [ -d "${S6_BOOT}/edgelet" ]; then
        _found=true
        stop_s6
    fi
    [ "$_found" = true ] || stop_fallback
    rm -rf /etc/s6/edgelet
}

# check_daemon_stopped ends the script while the daemon runs. It would go on
# without its files and write to the data directories again.
check_daemon_stopped() {
    _waited=0
    while [ -n "$(daemon_pids)" ]; do
        if [ "$_waited" -ge 30 ]; then
            die "Edgelet is still running (process $(daemon_pids | tr '\n' ' ')), so its files were not deleted. Stop it, then run this script again."
        fi
        sleep 1
        _waited=$((_waited + 1))
    done
}

# drain_microservices stops the microservices of the embedded engine and removes
# their network. A stop of the service alone leaves the network until a reboot.
# With shutdownPolicy=leave-running, microservices also run while the service is
# stopped. Only Edgelet can remove them completely, so it is started again.
drain_microservices() {
    [ -x "$BINARY_PATH" ] && [ -n "$(microservice_pids)" ] || return 0
    info "Stopping microservices"
    # Up to v1.2.0-rc.1, containerd has its own service and can run without the daemon.
    if [ -z "$(daemon_pids)" ] && ! pgrep -f '[e]dgelet runtime-bootstrap' >/dev/null 2>&1; then
        rm -f /run/edgelet/containerd.sock
        start_edgelet_service >/dev/null 2>&1 || true
    fi
    _waited=0
    while [ ! -S /run/edgelet/containerd.sock ] && [ "$_waited" -lt 30 ]; do
        sleep 1
        _waited=$((_waited + 1))
    done
    # Without containerd, a drain only waits for its time limit.
    [ -S /run/edgelet/containerd.sock ] || return 0
    # Edgelet that has just started can still start microservices during the first drain.
    "$BINARY_PATH" --quiet runtime drain --direct \
        || "$BINARY_PATH" --quiet runtime drain --direct \
        || info "Some microservices did not stop in time."
}

# kill_microservices gives the processes 10 s after SIGTERM, as Edgelet does.
kill_microservices() {
    # shellcheck disable=SC2046 # one argument per process
    kill -TERM $(microservice_pids) 2>/dev/null || true
    _waited=0
    while [ -n "$(microservice_pids)" ] && [ "$_waited" -lt 10 ]; do
        sleep 1
        _waited=$((_waited + 1))
    done
    # shellcheck disable=SC2046
    kill -KILL $(microservice_pids) 2>/dev/null || true
    sleep 1
}

# stop_left_microservices is for microservices that no drain could stop.
stop_left_microservices() {
    [ -n "$(microservice_pids)" ] || return 0
    info "Stopping microservices without containerd. Their network stays until a reboot."
    # Up to v1.1.5, this command has no --force. While containerd runs, the
    # microservices are in use and stay.
    if ! "$BINARY_PATH" --quiet runtime reap-orphans --force \
        && ! pgrep -f '[e]dgelet runtime-bootstrap|[-]-edgelet-containerd-child' >/dev/null 2>&1; then
        kill_microservices
    fi
    if [ -n "$(microservice_pids)" ]; then
        echo "ERROR: microservices are still running, so the data was not deleted. Reboot, then run this script again." >&2
        exit 1
    fi
}

# host_engine NAME ARGS runs docker or podman against the engine of this host. A
# Docker context or an environment variable can name another host.
host_engine() {
    _name="$1"
    shift
    case "$_name" in
        docker) env -u DOCKER_TLS -u DOCKER_TLS_VERIFY docker --host unix:///var/run/docker.sock "$@" ;;
        podman) env -u CONTAINER_HOST -u CONTAINER_CONNECTION podman "$@" ;;
    esac
}

# engine_microservices prints the containers that Edgelet created in Docker or
# Podman. It fails when the engine does not answer.
engine_microservices() {
    host_engine "$1" ps -aq --filter label=app.kubernetes.io/managed-by=edgelet \
        --filter label=edgelet.iofog.org/microservice-uid 2>/dev/null
}

# remove_engine_microservices removes the microservices that run in Docker or
# Podman. A stop of Edgelet leaves them running, and nothing manages them any more.
remove_engine_microservices() {
    for _engine in docker podman; do
        command -v "$_engine" >/dev/null 2>&1 || continue
        if ! _ids=$(engine_microservices "$_engine"); then
            info "${_engine} does not answer. If Edgelet used it, remove its containers by hand."
            continue
        fi
        if [ -n "$_ids" ]; then
            info "Removing microservices from ${_engine}"
            # shellcheck disable=SC2086 # one argument per container
            host_engine "$_engine" stop $_ids >/dev/null 2>&1 || true
            # shellcheck disable=SC2086
            host_engine "$_engine" rm -f $_ids >/dev/null 2>&1 || true
        fi
        if ! _ids=$(engine_microservices "$_engine") || [ -n "$_ids" ]; then
            echo "ERROR: ${_engine} could not remove all microservices, so the data was not deleted. Remove them, then run this script again." >&2
            exit 1
        fi
        remove_engine_network "$_engine"
    done
}

# remove_engine_network removes the network that Edgelet created, unless another
# container uses it. Docker would also remove it while that container is stopped.
remove_engine_network() {
    _network=$(host_engine "$1" network ls -q --filter name='^edgelet$' --filter label=edgelet=true 2>/dev/null || true)
    [ -n "$_network" ] || return 0
    if [ -n "$(host_engine "$1" ps -aq --filter network=edgelet 2>/dev/null || echo unknown)" ] \
        || ! host_engine "$1" network rm "$_network" >/dev/null 2>&1; then
        info "The network edgelet stays in $1, another container uses it."
    fi
}

# remove_bridge removes the bridge of the embedded engine. The bundle has its own ip command.
remove_bridge() {
    [ -d /sys/class/net/edgelet0 ] || return 0
    ip link delete edgelet0 2>/dev/null \
        || /var/lib/edgelet/data/current/bin/ip link delete edgelet0 2>/dev/null \
        || info "The network bridge edgelet0 stays until a reboot."
}

# Nothing takes the microservices over after an uninstall, so the daemon must
# stop them, also with shutdownPolicy=leave-running.
if [ "$OS" = linux ]; then
    mkdir -p /run/edgelet
    drain_microservices
    echo requested > /run/edgelet/drain-on-stop
fi
remove_init_service

# Edgelet that runs as a container
EDGELET_CONTAINER_NAME="${EDGELET_CONTAINER_NAME:-edgelet}"
docker rm -f "$EDGELET_CONTAINER_NAME" 2>/dev/null || true
podman rm -f "$EDGELET_CONTAINER_NAME" 2>/dev/null || true

if [ "$OS" = linux ]; then
    rm -f /run/edgelet/drain-on-stop
    check_daemon_stopped
    stop_left_microservices
    remove_engine_microservices
    remove_bridge
    lazy_umount_edgelet
    _mount=$(edgelet_mounts | head -n 1)
    if [ "$REMOVE_DATA" = true ] && [ -n "$_mount" ]; then
        die "${_mount} is still mounted, so the data was not deleted. Unmount it, then run this script again."
    fi
fi

if [ -e /sys/fs/selinux/enforce ] && semodule -l 2>/dev/null | grep -q '^edgelet\([[:space:]]\|$\)'; then
    semodule -r edgelet || info "Could not remove the SELinux policy module. Do it with: semodule -r edgelet"
fi

rm -f "$BINARY_PATH"
info "Binary removed."

case "$OS" in
    linux)
        rm -rf /usr/libexec/edgelet
        rm -f /etc/bash_completion.d/edgelet
        info "Init helpers removed from /usr/libexec/edgelet/"
        ;;
esac

rm -rf "$SHARE_DIR"
info "Bundled scripts removed from ${SHARE_DIR}/"

if [ "${REMOVE_DATA}" = "true" ]; then
    info "Removing agent data directories..."
    case "$OS" in
        linux)
            for _dir in /var/lib/edgelet /var/lib/edgelet-containerd /run/edgelet \
                /var/log/edgelet /var/backups/edgelet /etc/edgelet; do
                remove_data_dir "$_dir"
            done
            # Address list of the bridge.
            rm -rf /var/lib/cni/networks/edgelet
            rmdir /var/lib/cni/networks /var/lib/cni/results /var/lib/cni 2>/dev/null || true
            # Links to files that were in the data directories.
            for _link in /usr/local/bin/containerd-shim-runc-v2 /usr/local/bin/crun \
                /etc/cni/net.d/10-edgelet.conflist; do
                case "$(readlink "$_link" 2>/dev/null)" in
                    /var/lib/edgelet*) [ -e "$_link" ] || rm -f "$_link" ;;
                esac
            done
            ;;
        darwin)
            rm -rf /var/lib/edgelet
            rm -rf /var/run/edgelet
            rm -rf /var/log/edgelet
            rm -rf /var/backups/edgelet
            rm -rf /etc/edgelet
            ;;
        windows)
            _pd=$(windows_program_data_edgelet)
            rm -rf "${_pd}/data"
            rm -rf "${_pd}/config"
            rm -rf "${_pd}/run"
            rm -rf "${_pd}/log"
            rm -rf "${_pd}/scripts"
            rm -rf "${_pd}"
            ;;
    esac
    info "Data, backups, and configuration removed."
else
    info "Data directories preserved (use --remove-data to remove):"
    case "$OS" in
        linux)
            info "  /var/lib/edgelet"
            info "  /var/lib/edgelet-containerd"
            info "  /run/edgelet"
            info "  /var/log/edgelet"
            info "  /var/backups/edgelet"
            info "  /etc/edgelet"
            ;;
        darwin)
            info "  /var/lib/edgelet"
            info "  /var/run/edgelet"
            info "  /var/log/edgelet"
            info "  /var/backups/edgelet"
            info "  /etc/edgelet"
            ;;
        windows)
            _pd=$(windows_program_data_edgelet)
            info "  ${_pd}/data"
            info "  ${_pd}/config"
            info "  ${_pd}/run"
            info "  ${_pd}/log"
            ;;
    esac
fi

info ""
info "Edgelet has been uninstalled."
