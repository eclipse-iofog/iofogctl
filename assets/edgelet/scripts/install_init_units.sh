#!/bin/sh
# Install edgelet init units, engine drop-ins, and container deployment host units.
set -e
set -x

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
EDGELET_DETECT_SOURCED=1
. "$SCRIPT_DIR/detect_init.sh"
init

CONTAINER_ENGINE="${CONTAINER_ENGINE:-edgelet}"
DEPLOYMENT_TYPE="${DEPLOYMENT_TYPE:-native}"
EDGELET_INSTALL_MODE="${EDGELET_INSTALL_MODE:-native}"
EDGELET_CONTAINER_IMAGE="${EDGELET_CONTAINER_IMAGE:-}"
EDGELET_TZ="${EDGELET_TZ:-Etc/UTC}"
EDGELET_LIBEXEC="/usr/libexec/edgelet"
EDGELET_CONTAINER_NAME="${EDGELET_CONTAINER_NAME:-edgelet}"

. "$SCRIPT_DIR/lib/common.sh"
. "$SCRIPT_DIR/lib/container_engine.sh"
. "$SCRIPT_DIR/lib/container_mounts.sh"
. "$SCRIPT_DIR/lib/paths.sh"
. "$SCRIPT_DIR/lib/receipt.sh"
. "$SCRIPT_DIR/lib/service.sh"
. "$SCRIPT_DIR/lib/init-service.sh"
. "$SCRIPT_DIR/lib/init-layout.sh"
init_platform_paths "$EDGELET_OS"
BINARY_PATH="$(binary_path_for_os "$EDGELET_OS")"

install_shutdown_helper() {
 mkdir -p "${EDGELET_LIBEXEC}"
 cat > "/usr/libexec/edgelet/edgelet-shutdown" << 'EDGELET_SHUTDOWN_ONE_SERVICE_EOF'
#!/bin/sh
# edgelet-shutdown: shared stop entry for all init systems.
#
# A service stop leaves microservices running. When the host goes down, this
# script asks the daemon to stop them cleanly first.
#
# --mark-only records the request without stopping the daemon, for supervisors
# that send the stop signal themselves.
set -e
EDGELET="${EDGELET_BIN:-/usr/local/bin/edgelet}"
EDGELET_RUN_DIR="${EDGELET_RUN_DIR:-/run/edgelet}"

host_going_down() {
    # Set by the procd script.
    [ "${EDGELET_HOST_SHUTDOWN:-}" = 1 ] && return 0
    if [ -d /run/systemd/system ]; then
        [ "$(systemctl is-system-running 2>/dev/null || true)" = stopping ]
        return
    fi
    # OpenRC
    [ "${RC_GOINGDOWN:-}" = YES ] && return 0
    [ "${RC_RUNLEVEL:-}" = shutdown ] && return 0
    # SysV and Upstart export RUNLEVEL to their scripts.
    case "${RUNLEVEL:-}" in 0 | 6) return 0 ;; esac
    if [ -z "${RUNLEVEL:-}" ] && command -v runlevel >/dev/null 2>&1; then
        case "$(runlevel 2>/dev/null || true)" in *" 0" | *" 6") return 0 ;; esac
    fi
    # runit
    [ -x /etc/runit/stopit ] && [ -d /etc/runit ] && return 0
    return 1
}

if [ "${1:-}" = --mark-only ]; then
    if host_going_down; then
        mkdir -p "${EDGELET_RUN_DIR}"
        echo requested > "${EDGELET_RUN_DIR}/drain-on-stop"
    fi
    exit 0
fi

if host_going_down; then
    exec "${EDGELET}" shutdown --drain "$@"
fi
exec "${EDGELET}" shutdown "$@"
EDGELET_SHUTDOWN_ONE_SERVICE_EOF
 chmod 755 "/usr/libexec/edgelet/edgelet-shutdown"
}
# For v1.2.0-rc.1 and earlier. v1.1.5 has no shutdown --drain, and with two
# services edgelet-containerd stops microservices at a host shutdown.
install_shutdown_helper_two_services() {
 mkdir -p "${EDGELET_LIBEXEC}"
 cat > "/usr/libexec/edgelet/edgelet-shutdown" << 'EDGELET_SHUTDOWN_EOF'
#!/bin/sh
# edgelet-shutdown — shared control-plane stop entry for all init systems (Plan 10).
# Plan 11: v1 default skips MS drain on control stop (shutdownPolicy=leave-running for docker/podman;
# embedded split uses attach-only). shutdownGracePeriodSeconds applies to optional maintenance drain
# and data-plane (edgelet-containerd) stop — not control-plane MS drain by default.
set -e
EDGELET="${EDGELET_BIN:-/usr/local/bin/edgelet}"
exec "${EDGELET}" shutdown "$@"
EDGELET_SHUTDOWN_EOF
 chmod 755 "/usr/libexec/edgelet/edgelet-shutdown"
}
write_systemd_edgelet_service() {
 cat > "/etc/systemd/system/edgelet.service" << 'EDGELET_SYSTEMD_EDGELET_SERVICE_EOF'
[Unit]
Description=Edgelet
Documentation=https://github.com/eclipse-iofog/edgelet
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=300
StartLimitBurst=20

[Service]
Type=simple
ExecStartPre=/bin/sh -c 'mountpoint -q /sys/fs/bpf || mount -t bpf bpf /sys/fs/bpf 2>/dev/null || true'
ExecStart=/usr/local/bin/edgelet daemon
ExecStop=/usr/libexec/edgelet/edgelet-shutdown
Restart=always
RestartSec=2s
# shutdownGracePeriodSeconds (90) plus 30s. A drain runs only at host shutdown or with shutdownPolicy=drain-all.
TimeoutStopSec=120s
# Microservices and their shims must outlive the daemon.
KillMode=process
Delegate=yes
DelegateSubgroup=supervisor
KillSignal=SIGTERM
SendSIGKILL=yes
User=root
StandardOutput=journal
StandardError=journal
SyslogIdentifier=edgelet

# The embedded engine needs host paths under /etc/cni, /run, /var and /opt.
NoNewPrivileges=no

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
EDGELET_SYSTEMD_EDGELET_SERVICE_EOF
 chmod 644 "/etc/systemd/system/edgelet.service"
}
write_systemd_edgelet_containerd_service() {
 cat > "/etc/systemd/system/edgelet-containerd.service" << 'EDGELET_SYSTEMD_EDGELET_CONTAINERD_SERVICE_EOF'
# Edgelet embedded containerd (data plane) — Plan 11 workload continuity
[Unit]
Description=Edgelet embedded containerd (data plane)
Documentation=https://github.com/eclipse-iofog/edgelet
Before=edgelet.service
After=network-online.target
Wants=network-online.target
StartLimitIntervalSec=300
StartLimitBurst=5
# Intentionally NOT PartOf=edgelet.service: control restart/stop must not
# stop the data plane (Plan 11 attach-only). Full teardown: stop both units.

[Service]
Type=simple
ExecStartPre=/bin/sh -c 'mountpoint -q /sys/fs/bpf || mount -t bpf bpf /sys/fs/bpf 2>/dev/null || true'
ExecStart=/usr/local/bin/edgelet runtime-bootstrap
# Reap only after a verified data-plane drain (receipt under /run/edgelet).
ExecStopPost=-/usr/local/bin/edgelet runtime reap-orphans
Restart=always
RestartSec=5s
# Data-plane stop: drain MS via runtime-bootstrap SIGTERM handler + shutdownGracePeriodSeconds
TimeoutStopSec=120s
KillMode=process
KillSignal=SIGTERM
SendSIGKILL=yes
User=root
StandardOutput=journal
StandardError=journal
SyslogIdentifier=edgelet-containerd
Delegate=yes
DelegateSubgroup=containerd
NoNewPrivileges=no
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
EDGELET_SYSTEMD_EDGELET_CONTAINERD_SERVICE_EOF
 chmod 644 "/etc/systemd/system/edgelet-containerd.service"
}
write_systemd_dropin_docker() {
 cat > "/etc/systemd/system/edgelet.service.d/docker.conf" << 'EDGELET_SYSTEMD_DROPIN_DOCKER_EOF'
# Engine ordering drop-in — docker (Plan 10). Installed when containerEngine=docker.
[Unit]
After=network-online.target docker.service
Wants=docker.service
EDGELET_SYSTEMD_DROPIN_DOCKER_EOF
 chmod 644 "/etc/systemd/system/edgelet.service.d/docker.conf"
}
write_systemd_dropin_podman() {
 cat > "/etc/systemd/system/edgelet.service.d/podman.conf" << 'EDGELET_SYSTEMD_DROPIN_PODMAN_EOF'
# Engine ordering drop-in — podman (Plan 10). Installed when containerEngine=podman.
[Unit]
After=network-online.target podman.socket
Wants=podman.socket
EDGELET_SYSTEMD_DROPIN_PODMAN_EOF
 chmod 644 "/etc/systemd/system/edgelet.service.d/podman.conf"
}
write_systemd_dropin_edgelet() {
 cat > "/etc/systemd/system/edgelet.service.d/edgelet.conf" << 'EDGELET_SYSTEMD_DROPIN_EDGELET_EOF'
# Engine ordering drop-in — embedded edgelet (Plan 11). Installed when containerEngine=edgelet.
[Unit]
Wants=edgelet-containerd.service
After=network-online.target edgelet-containerd.service

[Service]
Environment=EDGELET_RUNTIME_SPLIT=1
# Control-plane stop: default leave-running (skip MS drain). Grace + buffer matches shutdownGracePeriodSeconds default 90.
TimeoutStopSec=120s
EDGELET_SYSTEMD_DROPIN_EDGELET_EOF
 chmod 644 "/etc/systemd/system/edgelet.service.d/edgelet.conf"
}
write_openrc_edgelet_init() {
 cat > "/etc/init.d/edgelet" << 'EDGELET_OPENRC_ONE_SERVICE_EOF'
#!/sbin/openrc-run

name="edgelet"
description="Edgelet"
command="/usr/local/bin/edgelet"
command_args="daemon"
supervisor="supervise-daemon"
respawn_delay=2
respawn_max=0
respawn_period=3600
command_user="root"
pidfile="/run/${RC_SVCNAME}.pid"
output_log="/var/log/edgelet/daemon.log"
error_log="/var/log/edgelet/daemon.log"
shutdown="/usr/libexec/edgelet/edgelet-shutdown"

depend() {
    # Alpine does not mount the cgroup filesystem by itself.
    want cgroups
    after net
    after firewall
%%EDGELET_ENGINE_NEED%%
}

start_pre() {
    mountpoint -q /sys/fs/bpf 2>/dev/null || mount -t bpf bpf /sys/fs/bpf 2>/dev/null || true
    /usr/local/bin/edgelet cgroup-preflight || return $?
}

stop() {
    ebegin "Stopping ${RC_SVCNAME}"
    if ! "${shutdown}"; then
        # Fallback when EdgeletAPI is down: single TERM/KILL, no SSD --retry (hangs after graceful stop).
        if [ -f "${pidfile}" ]; then
            _pid=$(cat "${pidfile}" 2>/dev/null || true)
            if [ -n "${_pid}" ] && kill -0 "${_pid}" 2>/dev/null; then
                kill -TERM "${_pid}" 2>/dev/null || true
                sleep 2
                kill -KILL "${_pid}" 2>/dev/null || true
            fi
        fi
        rm -f "${pidfile}" /run/edgelet/edgelet.pid 2>/dev/null || true
        eend 1
        return 1
    fi
    rm -f "${pidfile}" /run/edgelet/edgelet.pid 2>/dev/null || true
    eend 0
}
EDGELET_OPENRC_ONE_SERVICE_EOF
 chmod 755 "/etc/init.d/edgelet"
}
# For the embedded engine of v1.2.0-rc.1 and earlier.
write_openrc_edgelet_init_two_services() {
 cat > "/etc/init.d/edgelet" << 'EDGELET_OPENRC_EDGELET_INIT_EOF'
#!/sbin/openrc-run

name="edgelet"
description="Edgelet daemon (control plane)"
command="/usr/local/bin/edgelet"
command_args="daemon"
supervisor="supervise-daemon"
respawn_delay=2
respawn_max=0
respawn_period=3600
command_user="root"
pidfile="/run/${RC_SVCNAME}.pid"
output_log="/var/log/edgelet/daemon.log"
error_log="/var/log/edgelet/daemon.log"
shutdown="/usr/libexec/edgelet/edgelet-shutdown"

depend() {
 need net
 after firewall
%%EDGELET_ENGINE_NEED%%
}

wait_containerd_attach_socket() {
 _timeout="${EDGELET_ATTACH_WAIT_SEC:-120}"
 _elapsed=0
 _sock="/run/edgelet/containerd.sock"
 while [ "${_elapsed}" -lt "${_timeout}" ]; do
 if [ -S "${_sock}" ] || [ -S /var/run/edgelet/containerd.sock ]; then
 [ -S "${_sock}" ] || _sock="/var/run/edgelet/containerd.sock"
 _ctr=""
 if [ -x /var/lib/edgelet/data/current/bin/ctr ]; then
 _ctr=/var/lib/edgelet/data/current/bin/ctr
 elif command -v ctr >/dev/null 2>&1; then
 _ctr=ctr
 fi
 if [ -z "${_ctr}" ] || "${_ctr}" --address "${_sock}" version >/dev/null 2>&1; then
 return 0
 fi
 fi
 sleep 2
 _elapsed=$(( _elapsed + 2 ))
 done
 ewarn "data-plane containerd socket not ready after ${_timeout}s"
 return 1
}

start_pre() {
 /usr/local/bin/edgelet cgroup-preflight || return $?
 if [ -f /etc/init.d/edgelet-containerd ]; then
 export EDGELET_RUNTIME_SPLIT=1
 wait_containerd_attach_socket || return $?
 fi
}

stop_pre() {
 if [ -f /etc/init.d/edgelet-containerd ]; then
 export EDGELET_RUNTIME_SPLIT=1
 fi
}

stop() {
 ebegin "Stopping ${RC_SVCNAME}"
 if ! "${shutdown}"; then
 # Fallback when EdgeletAPI is down: single TERM/KILL, no SSD --retry (hangs after graceful stop).
 if [ -f "${pidfile}" ]; then
 _pid=$(cat "${pidfile}" 2>/dev/null || true)
 if [ -n "${_pid}" ] && kill -0 "${_pid}" 2>/dev/null; then
 kill -TERM "${_pid}" 2>/dev/null || true
 sleep 2
 kill -KILL "${_pid}" 2>/dev/null || true
 fi
 fi
 rm -f "${pidfile}" /run/edgelet/edgelet.pid 2>/dev/null || true
 eend 1
 return 1
 fi
 rm -f "${pidfile}" /run/edgelet/edgelet.pid 2>/dev/null || true
 # Plan 11 split: data-plane containerd is edgelet-containerd service — do not reap child here.
 if [ ! -f /etc/init.d/edgelet-containerd ]; then
 _pids=$(pgrep -f edgelet-containerd-child 2>/dev/null || true)
 for _p in ${_pids}; do kill -TERM "${_p}" 2>/dev/null || true; done
 sleep 2
 _pids=$(pgrep -f edgelet-containerd-child 2>/dev/null || true)
 for _p in ${_pids}; do kill -KILL "${_p}" 2>/dev/null || true; done
 fi
 eend 0
}
EDGELET_OPENRC_EDGELET_INIT_EOF
 chmod 755 "/etc/init.d/edgelet"
}
write_openrc_edgelet_containerd_init() {
 cat > "/etc/init.d/edgelet-containerd" << 'EDGELET_OPENRC_EDGELET_CONTAINERD_INIT_EOF'
#!/sbin/openrc-run

# Edgelet embedded containerd (data plane) — Plan 11 workload continuity
name="edgelet-containerd"
description="Edgelet embedded containerd (data plane)"
command="/usr/local/bin/edgelet"
command_args="runtime-bootstrap"
supervisor="supervise-daemon"
respawn_delay=5
respawn_max=5
respawn_period=300
command_user="root"
pidfile="/run/${RC_SVCNAME}.pid"
output_log="/var/log/edgelet/containerd.log"
error_log="/var/log/edgelet/containerd.log"

depend() {
 # Alpine does not mount the cgroup filesystem by itself.
 want cgroups
 need net
 need edgelet-cgroup-prep
 before edgelet
}

start_pre() {
 # C3: light preflight only; primary cgroup bootstrap is in runtime-bootstrap (C1).
 mountpoint -q /sys/fs/bpf 2>/dev/null || mount -t bpf bpf /sys/fs/bpf 2>/dev/null || true
 /usr/local/bin/edgelet cgroup-preflight || return $?
}

start_post() {
 # Block dependency satisfaction until CRI socket answers (Plan 11 split).
 _timeout="${EDGELET_CONTAINERD_READY_SEC:-120}"
 _elapsed=0
 _sock="/run/edgelet/containerd.sock"
 while [ "${_elapsed}" -lt "${_timeout}" ]; do
 if [ -S "${_sock}" ] || [ -S /var/run/edgelet/containerd.sock ]; then
 [ -S "${_sock}" ] || _sock="/var/run/edgelet/containerd.sock"
 _ctr=""
 if [ -x /var/lib/edgelet/data/current/bin/ctr ]; then
 _ctr=/var/lib/edgelet/data/current/bin/ctr
 elif command -v ctr >/dev/null 2>&1; then
 _ctr=ctr
 fi
 if [ -z "${_ctr}" ] || "${_ctr}" --address "${_sock}" version >/dev/null 2>&1; then
 return 0
 fi
 fi
 sleep 2
 _elapsed=$(( _elapsed + 2 ))
 done
 ewarn "containerd socket not ready after ${_timeout}s"
 return 1
}

stop() {
 ebegin "Stopping ${RC_SVCNAME}"
 if [ -f "${pidfile}" ]; then
 _pid=$(cat "${pidfile}" 2>/dev/null || true)
 if [ -n "${_pid}" ] && kill -0 "${_pid}" 2>/dev/null; then
 # supervise-daemon ends before the data plane has drained. Wait for
 # both, or a restart runs two data planes at the same time.
 _child=$(pgrep -P "${_pid}" 2>/dev/null || true)
 kill -TERM "${_pid}" 2>/dev/null || true
 _grace="${EDGELET_CONTAINERD_STOP_SEC:-120}"
 _elapsed=0
 while kill -0 "${_pid}" 2>/dev/null || { [ -n "${_child}" ] && kill -0 "${_child}" 2>/dev/null; }; do
 if [ "${_elapsed}" -ge "${_grace}" ]; then
 ewarn "data plane did not drain within ${_grace}s"
 kill -KILL "${_pid}" ${_child} 2>/dev/null || true
 break
 fi
 sleep 2
 _elapsed=$(( _elapsed + 2 ))
 done
 fi
 fi
 rm -f "${pidfile}" 2>/dev/null || true
 # Reap only after a verified data-plane drain (receipt under /run/edgelet).
 /usr/local/bin/edgelet runtime reap-orphans || ewarn "orphan reap exited non-zero"
 eend 0
}
EDGELET_OPENRC_EDGELET_CONTAINERD_INIT_EOF
 chmod 755 "/etc/init.d/edgelet-containerd"
}
# For v1.2.0-rc.1 and earlier. Later versions prepare the cgroups themselves.
write_openrc_edgelet_cgroup_prep_init() {
 cat > "/etc/init.d/edgelet-cgroup-prep" << 'EDGELET_OPENRC_EDGELET_CGROUP_PREP_INIT_EOF'
#!/sbin/openrc-run

# Early cgroup v2 delegation for LXC/VM machine roots (OrbStack Alpine, etc.).
# Moby/dind-style reparent before enabling subtree_control on root and /.lxc.
name="edgelet-cgroup-prep"
description="Edgelet cgroup delegation prep (machine root)"

depend() {
 before edgelet-containerd edgelet
}

cgroup_delegate_controllers() {
 _dir="$1"
 _ctrl="${_dir}/cgroup.controllers"
 _sub="${_dir}/cgroup.subtree_control"
 [ -f "${_ctrl}" ] || return 0
 for _c in cpu memory pids; do
 grep -qw "${_c}" "${_ctrl}" 2>/dev/null || continue
 grep -qw "${_c}" "${_sub}" 2>/dev/null && continue
 echo "+${_c}" >> "${_sub}" 2>/dev/null || true
 done
}

cgroup_reparent_procs() {
 _from="$1"
 _to="$2"
 [ -f "${_from}/cgroup.procs" ] || return 0
 [ -s "${_from}/cgroup.procs" ] || return 0
 mkdir -p "${_to}"
 xargs -rn1 < "${_from}/cgroup.procs" > "${_to}/cgroup.procs" 2>/dev/null || true
}

start() {
 # No-op on bare-metal / systemd VM layouts without LXC machine cgroup.
 [ -d /sys/fs/cgroup/.lxc ] || return 0

 ebegin "Preparing cgroup delegation for machine root"
 _cg="/sys/fs/cgroup"

 cgroup_reparent_procs "${_cg}" "${_cg}/init"
 cgroup_delegate_controllers "${_cg}"

 cgroup_reparent_procs "${_cg}/.lxc" "${_cg}/.lxc/init"
 cgroup_delegate_controllers "${_cg}/.lxc"

 eend 0
}

stop() {
 return 0
}
EDGELET_OPENRC_EDGELET_CGROUP_PREP_INIT_EOF
 chmod 755 "/etc/init.d/edgelet-cgroup-prep"
}
write_procd_edgelet() {
 cat > "/etc/init.d/edgelet" << 'EDGELET_PROCD_EDGELET_EOF'
#!/bin/sh /etc/rc.common
# Edgelet (OpenWrt procd)

START=99
STOP=10
USE_PROCD=1

start_service() {
    /usr/local/bin/edgelet cgroup-preflight || return $?

    procd_open_instance
    procd_set_param command /usr/local/bin/edgelet
    procd_append_param command daemon
    procd_set_param respawn 3600 5 0
    procd_set_param stdout 1
    procd_set_param stderr 1
    procd_close_instance
}

stop_service() {
    /usr/libexec/edgelet/edgelet-shutdown
}

# procd calls this instead of stop when the host goes down.
shutdown() {
    EDGELET_HOST_SHUTDOWN=1
    export EDGELET_HOST_SHUTDOWN
    stop
}
EDGELET_PROCD_EDGELET_EOF
 chmod 755 "/etc/init.d/edgelet"
}
write_sysvinit_edgelet() {
 cat > "$1" << 'EDGELET_SYSVINIT_EDGELET_EOF'
#!/bin/sh
### BEGIN INIT INFO
# Provides:          edgelet
# Required-Start:    $network $remote_fs
# Required-Stop:     $network $remote_fs
# Default-Start:     2 3 4 5
# Default-Stop:      0 1 6
# Short-Description: Edgelet daemon
### END INIT INFO
# chkconfig: 2345 99 01
#
# For SysV init and BusyBox init. It needs /bin/sh and no function library.
# These init systems do not start a service again that has ended, so a loop in
# this script does.

# BusyBox init starts scripts with umask 0. The log and the data would be
# writable for everyone.
umask 022

DAEMON=/usr/local/bin/edgelet
SHUTDOWN=/usr/libexec/edgelet/edgelet-shutdown
LOG=/var/log/edgelet/daemon.log
LOOP_PID=/var/run/edgelet-loop.pid
# Not /run/edgelet.pid: "edgelet shutdown" waits until that file is gone.
PIDFILE=/var/run/edgelet-daemon.pid
# Red Hat systems stop only the services that have this file when the host goes down.
LOCK=/var/lock/subsys/edgelet
RESTART_WAIT=2
# When the shutdown helper did not stop the daemon: time for SIGTERM before SIGKILL.
KILL_WAIT=30

# running FILE WORDS: the process in FILE is alive and its command line has WORDS.
running() {
    _pid=$(cat "$1" 2>/dev/null) && [ -n "$_pid" ] || return 1
    tr '\0' ' ' 2>/dev/null <"/proc/$_pid/cmdline" | grep -q "$2"
}

daemon_running() { running "$PIDFILE" 'edgelet daemon'; }
loop_running() { running "$LOOP_PID" 'edgelet loop'; }

loop() {
    trap '' HUP
    # The loop goes on until it has written the PID of a daemon it just started,
    # so that stop finds it.
    _stop=
    trap '_stop=1' TERM
    while [ -z "$_stop" ]; do
        "$DAEMON" daemon &
        echo $! >"$PIDFILE"
        wait $!
        _status=$?
        [ -z "$_stop" ] || break
        echo "edgelet ended with status $_status, starting it again in $RESTART_WAIT s"
        sleep "$RESTART_WAIT" &
        wait $!
    done
}

start() {
    if loop_running; then
        echo "edgelet is already running"
        return 0
    fi
    # The loop was killed. A second daemon can't run beside the first one.
    if daemon_running; then
        stop
    fi
    echo "Starting edgelet"
    mkdir -p "${LOG%/*}"
    "$DAEMON" cgroup-preflight || return $?
    if command -v setsid >/dev/null 2>&1; then
        setsid "$SELF" loop </dev/null >>"$LOG" 2>&1 &
    else
        "$SELF" loop </dev/null >>"$LOG" 2>&1 &
    fi
    echo $! >"$LOOP_PID"
    if [ -d "${LOCK%/*}" ]; then
        touch "$LOCK" || true
    fi
}

stop() {
    echo "Stopping edgelet"
    if loop_running; then
        kill -TERM "$(cat "$LOOP_PID")"
        _waited=0
        while loop_running && [ "$_waited" -lt 5 ]; do
            sleep 1
            _waited=$((_waited + 1))
        done
    fi
    rm -f "$LOOP_PID"
    if daemon_running; then
        "$SHUTDOWN"
    fi
    if daemon_running; then
        _daemon=$(cat "$PIDFILE")
        kill -TERM "$_daemon" 2>/dev/null
        _waited=0
        while daemon_running && [ "$_waited" -lt "$KILL_WAIT" ]; do
            sleep 1
            _waited=$((_waited + 1))
        done
        if daemon_running; then
            kill -KILL "$_daemon"
        fi
    fi
    rm -f "$PIDFILE" "$LOCK"
}

# With BusyBox init, the shutdown script rcK stops the services. SysV init sets
# RUNLEVEL, and the shutdown helper reads that.
if tr '\0' ' ' 2>/dev/null <"/proc/$PPID/cmdline" | grep -q '/rcK\( \|$\)'; then
    EDGELET_HOST_SHUTDOWN=1
    export EDGELET_HOST_SHUTDOWN
fi

SELF=$0
case $SELF in
    /*) ;;
    *) SELF=$PWD/$SELF ;;
esac

case "${1:-}" in
    start) start ;;
    stop) stop ;;
    restart | force-reload)
        stop
        start
        ;;
    status)
        if daemon_running; then
            echo "edgelet is running"
        else
            echo "edgelet is stopped"
            exit 3
        fi
        ;;
    loop) loop ;;
    *)
        echo "Usage: $0 {start|stop|restart|status}"
        exit 2
        ;;
esac
EDGELET_SYSVINIT_EDGELET_EOF
 chmod 755 "$1"
}
write_upstart_edgelet() {
 cat > "/etc/init/edgelet.conf" << 'EDGELET_UPSTART_EDGELET_EOF'
description "Edgelet"
author "Datasance"

start on runlevel [2345]
stop on runlevel [!2345]

respawn
respawn limit 20 300

pre-start script
    /usr/local/bin/edgelet cgroup-preflight || exit $?
end script

exec /usr/local/bin/edgelet daemon >> /var/log/edgelet/daemon.log 2>&1

# pre-stop, not post-stop: the daemon must still run to stop microservices.
pre-stop script
    /usr/libexec/edgelet/edgelet-shutdown || true
end script
EDGELET_UPSTART_EDGELET_EOF
 chmod 644 "/etc/init/edgelet.conf"
}
write_s6_run() {
 cat > "$1" << 'EDGELET_S6_RUN_EOF'
#!/bin/sh
exec 2>&1
/usr/local/bin/edgelet cgroup-preflight || exit $?
exec /usr/local/bin/edgelet daemon
EDGELET_S6_RUN_EOF
 chmod 755 "$1"
}
write_s6_finish() {
 cat > "$1" << 'EDGELET_S6_FINISH_EOF'
#!/bin/sh
/usr/libexec/edgelet/edgelet-shutdown 2>/dev/null || true
exit "${1:-0}"
EDGELET_S6_FINISH_EOF
 chmod 755 "$1"
}
write_runit_run() {
 cat > "/etc/runit/edgelet/run" << 'EDGELET_RUNIT_RUN_EOF'
#!/bin/sh
LOG=/var/log/edgelet/daemon.log
exec 2>&1
/usr/local/bin/edgelet cgroup-preflight >>"$LOG" 2>&1 || exit $?
exec /usr/local/bin/edgelet daemon >>"$LOG" 2>&1
EDGELET_RUNIT_RUN_EOF
 chmod 755 "/etc/runit/edgelet/run"
}
write_runit_control() {
 mkdir -p /etc/runit/edgelet/control
 cat > "/etc/runit/edgelet/control/t" << 'EDGELET_RUNIT_CONTROL_EOF'
#!/bin/sh
# runit runs this before it sends SIGTERM. Exit 1 lets runit send the signal.
/usr/libexec/edgelet/edgelet-shutdown --mark-only 2>/dev/null || true
exit 1
EDGELET_RUNIT_CONTROL_EOF
 chmod 755 "/etc/runit/edgelet/control/t"
}
write_runit_finish() {
 cat > "/etc/runit/edgelet/finish" << 'EDGELET_RUNIT_FINISH_EOF'
#!/bin/sh
/usr/libexec/edgelet/edgelet-shutdown 2>/dev/null || true
exit "${1:-0}"
EDGELET_RUNIT_FINISH_EOF
 chmod 755 "/etc/runit/edgelet/finish"
}

openrc_engine_need_line() {
 case "$1" in
 docker) printf '%s\n' ' need docker' ;;
 podman) printf '%s\n' ' need podman' ;;
 edgelet) [ "$TWO_SERVICES" = false ] || printf '%s\n' ' need edgelet-containerd' ;;
 *) printf '%s\n' '' ;;
 esac
}

apply_openrc_engine_deps() {
 _eng="$1"
 _dest="$2"
 _need="$(openrc_engine_need_line "${_eng}")"
 if [ -f "${_dest}" ]; then
 # shellcheck disable=SC2016
 awk -v need="${_need}" '
 /%%EDGELET_ENGINE_NEED%%/ {
 if (need != "") print need
 next
 }
 { print }
 ' "${_dest}" > "${_dest}.tmp" && mv "${_dest}.tmp" "${_dest}"
 fi
}

install_systemd_dropin() {
	_dropdir="/etc/systemd/system/edgelet.service.d"
	mkdir -p "${_dropdir}"
	rm -f "${_dropdir}/docker.conf" "${_dropdir}/podman.conf" "${_dropdir}/edgelet.conf"
	case "$1" in
		docker) write_systemd_dropin_docker ;;
		podman) write_systemd_dropin_podman ;;
		edgelet) [ "$TWO_SERVICES" = false ] || write_systemd_dropin_edgelet ;;
	esac
}

# prepare_service_layout stops what must not run together with the new service
# files. install.sh has stopped Edgelet already when it replaced the binary.
prepare_service_layout() {
	_layout_init="$1"
	_layout_eng="$2"
	_had_two=false
	! has_containerd_service "$_layout_init" || _had_two=true
	if [ "$_had_two" != "$TWO_SERVICES" ]; then
		_node_engine=$(node_container_engine)
		stop_for_replace "$_layout_init" "${_node_engine:-$_layout_eng}" "$_layout_eng" "$BINARY_PATH" "$BINARY_PATH" false
	fi
	[ "$TWO_SERVICES" = true ] || retire_containerd_service "$_layout_init"
}

write_container_systemd_unit() {
	_engine="$1"
	_image="$2"
	_tz="$3"
	_run_bin=""
	case "$_engine" in
		docker) _run_bin="/usr/bin/docker" ;;
		podman) _run_bin="/usr/bin/podman" ;;
		*) echo "Error: container deployment requires docker or podman engine"; exit 1 ;;
	esac
	_sock_mount=$(container_engine_sock_mount)
	_vol_mounts=$(edgelet_container_volume_mounts)
	prepare_edgelet_container_host_dirs
	maybe_sudo tee /etc/systemd/system/edgelet.service > /dev/null <<EOF
[Unit]
Description=Edgelet agent container
After=network-online.target ${_engine}.service
Wants=network-online.target ${_engine}.service

[Service]
Restart=always
RestartSec=5
ExecStartPre=-${_run_bin} rm -f ${EDGELET_CONTAINER_NAME}
ExecStart=${_run_bin} run --rm --name ${EDGELET_CONTAINER_NAME} \
  -e TZ=${_tz} \
  -e EDGELET_DAEMON="container" \
  ${_sock_mount} \
  ${_vol_mounts} \
  --net=host --privileged --stop-timeout 60 \
  ${_image}
ExecStop=${_run_bin} stop ${EDGELET_CONTAINER_NAME}

[Install]
WantedBy=multi-user.target
EOF
	maybe_sudo systemctl daemon-reload
	maybe_sudo systemctl enable edgelet.service
	echo "# systemd container unit edgelet.service installed (engine=${_engine})"
}

write_container_openrc_init() {
	_engine="$1"
	_image="$2"
	_tz="$3"
	_run_bin=""
	case "$_engine" in
		docker) _run_bin="docker" ;;
		podman) _run_bin="podman" ;;
		*) echo "Error: container deployment requires docker or podman engine"; exit 1 ;;
	esac
	_sock_mount=$(container_engine_sock_mount)
	_vol_mounts=$(edgelet_container_volume_mounts)
	prepare_edgelet_container_host_dirs
	maybe_sudo tee /etc/init.d/edgelet > /dev/null <<EOF
#!/bin/sh
case "\$1" in
start)
	${_run_bin} run -d --rm --name ${EDGELET_CONTAINER_NAME} -e TZ=${_tz} -e EDGELET_DAEMON=container ${_sock_mount} \
	${_vol_mounts} \
	--net=host --privileged --stop-timeout 60 ${_image}
	;;
stop)
	${_run_bin} stop ${EDGELET_CONTAINER_NAME} 2>/dev/null || true
	# The engine removes the container a moment later. Until then the name is taken.
	_wait=0
	while [ "\$_wait" -lt 30 ] && ${_run_bin} ps -a --format '{{.Names}}' 2>/dev/null | grep -qx "${EDGELET_CONTAINER_NAME}"; do
		sleep 1
		_wait=\$((_wait + 1))
	done
	${_run_bin} rm -f ${EDGELET_CONTAINER_NAME} 2>/dev/null || true
	;;
restart)
	\$0 stop; \$0 start
	;;
status)
	if ${_run_bin} ps --format '{{.Names}}' 2>/dev/null | grep -qx "${EDGELET_CONTAINER_NAME}"; then
		echo "status: started"
	else
		echo "status: stopped"
		exit 3
	fi
	;;
*) echo "Usage: \$0 {start|stop|restart|status}"; exit 1 ;;
esac
EOF
	maybe_sudo chmod +x /etc/init.d/edgelet
	maybe_sudo rc-update add edgelet default 2>/dev/null || true
	echo "# OpenRC container init edgelet installed (engine=${_engine})"
}

install_container_init_units() {
	_engine="${CONTAINER_ENGINE:-docker}"
	_image="${EDGELET_CONTAINER_IMAGE:-}"
	_tz="${EDGELET_TZ:-Etc/UTC}"
	if [ -z "$_image" ]; then
		echo "Error: EDGELET_CONTAINER_IMAGE is required for container deployment"
		exit 1
	fi
	case "$INIT_SYSTEM" in
		systemd) write_container_systemd_unit "$_engine" "$_image" "$_tz" ;;
		openrc) write_container_openrc_init "$_engine" "$_image" "$_tz" ;;
		launchd)
			echo "# launchd container unit deferred to start_edgelet.sh on darwin"
			;;
		*)
			echo "Error: container deployment init unit not supported for init=$INIT_SYSTEM"
			exit 1
			;;
	esac
}

# stop_earlier_script_service stops Edgelet while its earlier init script is
# there. The new script does not know the process.
stop_earlier_script_service() {
	[ -f /var/run/edgelet.pid ] || return 0
	stop_edgelet_service "$1"
	# "edgelet shutdown" would wait for this file.
	rm -f /var/run/edgelet.pid
}

install_rc_links() {
	for _level in 0 1 2 3 4 5 6; do
		case "$_level" in 0 | 1 | 6) _link=K01edgelet ;; *) _link=S99edgelet ;; esac
		for _dir in "/etc/rc${_level}.d" "/etc/rc.d/rc${_level}.d"; do
			[ ! -d "$_dir" ] || ln -sfn /etc/init.d/edgelet "${_dir}/${_link}"
		done
	done
}

install_native_init_units() {
	_init="$INIT_SYSTEM"
	_eng="$CONTAINER_ENGINE"

	if [ "$EDGELET_OS" = "darwin" ] || [ "$_init" = "launchd" ]; then
		echo "# launchd native install deferred to start_edgelet.sh on darwin"
		return 0
	fi

	mkdir -p /var/log/edgelet
	TWO_SERVICES=false
	if binary_uses_one_service "$BINARY_PATH"; then
		install_shutdown_helper
	else
		install_shutdown_helper_two_services
		if [ "$_eng" = edgelet ] && [ -n "$(containerd_service_file "$_init")" ]; then
			TWO_SERVICES=true
		fi
	fi
	prepare_service_layout "$_init" "$_eng"
	case "${_init}" in
		systemd)
			mkdir -p /etc/cni/net.d /run/edgelet /run/containerd
			chmod 755 /run/edgelet /run/containerd 2>/dev/null || true
			write_systemd_edgelet_service
			[ "$TWO_SERVICES" = false ] || write_systemd_edgelet_containerd_service
			install_systemd_dropin "${_eng}"
			maybe_sudo systemctl daemon-reload
			if [ "$TWO_SERVICES" = true ]; then
				maybe_sudo systemctl enable edgelet-containerd 2>/dev/null || true
			fi
			maybe_sudo systemctl enable edgelet
			echo "# systemd unit edgelet.service installed (engine=${_eng})"
			;;
		openrc)
			if binary_uses_one_service "$BINARY_PATH"; then
				retire_cgroup_prep
			else
				write_openrc_edgelet_cgroup_prep_init
				maybe_sudo rc-update add edgelet-cgroup-prep sysinit 2>/dev/null || true
			fi
			if [ "$TWO_SERVICES" = true ]; then
				write_openrc_edgelet_init_two_services
				write_openrc_edgelet_containerd_init
			else
				write_openrc_edgelet_init
			fi
			apply_openrc_engine_deps "${_eng}" /etc/init.d/edgelet
			chmod 755 /etc/init.d/edgelet
			if [ "$TWO_SERVICES" = true ]; then
				maybe_sudo rc-update add edgelet-containerd default 2>/dev/null || true
			fi
			maybe_sudo rc-update add edgelet default 2>/dev/null || true
			echo "# OpenRC service edgelet installed (engine=${_eng})"
			;;
		procd)
			write_procd_edgelet
			maybe_sudo /etc/init.d/edgelet enable 2>/dev/null || true
			echo "# procd init script edgelet installed (engine=${_eng})"
			;;
		sysvinit)
			stop_earlier_script_service sysvinit
			write_sysvinit_edgelet /etc/init.d/edgelet
			if command -v update-rc.d >/dev/null 2>&1; then
				maybe_sudo update-rc.d edgelet defaults 2>/dev/null || true
			elif command -v chkconfig >/dev/null 2>&1; then
				maybe_sudo chkconfig --add edgelet 2>/dev/null || true
			else
				install_rc_links
			fi
			echo "# SysV init script edgelet installed"
			;;
		busybox)
			stop_earlier_script_service busybox
			# rcS starts the scripts whose names start with S.
			write_sysvinit_edgelet /etc/init.d/S99edgelet
			# Earlier releases wrote this file, as on SysV init.
			rm -f /etc/init.d/edgelet
			echo "# BusyBox init script S99edgelet installed"
			;;
		upstart)
			write_upstart_edgelet
			maybe_sudo initctl reload-configuration 2>/dev/null || true
			echo "# Upstart job edgelet installed"
			;;
		s6)
			_live=$(set +x; s6_live)
			for _dest in "${_live}/edgelet" "${S6_BOOT}/edgelet"; do
				# Only s6-linux-init has the second directory.
				[ "$_dest" = "${_live}/edgelet" ] || [ -d "$S6_BOOT" ] || continue
				mkdir -p "${_dest}"
				write_s6_run "${_dest}/run"
				write_s6_finish "${_dest}/finish"
			done
			rm -rf /etc/s6/edgelet
			echo "# s6 service installed under ${_live}/edgelet"
			if [ ! -d "$S6_BOOT" ]; then
				case "${_live}" in
					/run/* | /var/run/* | /tmp/*)
						info "WARNING: ${_live} is in memory. Add edgelet to the services that your system starts at boot."
						;;
				esac
			fi
			;;
		runit)
			mkdir -p /etc/runit/edgelet
			write_runit_run
			if binary_uses_one_service "$BINARY_PATH"; then
				write_runit_control
			else
				rm -f /etc/runit/edgelet/control/t
			fi
			write_runit_finish
			_live=$(set +x; runit_live)
			mkdir -p "${_live}"
			ln -sfn /etc/runit/edgelet "${_live}/edgelet"
			echo "# runit service installed under /etc/runit/edgelet"
			;;
		launchd)
			echo "# launchd native install deferred to start_edgelet.sh on darwin"
			;;
		windows)
			echo "# windows init unit stubs: use edgelet.exe service tooling when available"
			;;
		*)
			echo "Error: no supported init system detected (${_init})"
			exit 1
			;;
	esac
}

case "$EDGELET_INSTALL_MODE" in
	container) install_container_init_units ;;
	native|"") install_native_init_units ;;
	*) echo "Error: unknown EDGELET_INSTALL_MODE=$EDGELET_INSTALL_MODE"; exit 1 ;;
esac
