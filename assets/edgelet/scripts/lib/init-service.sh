#!/bin/sh
# Find, stop and remove the edgelet service. This is a copy of
# scripts/lib/init-service.sh in the edgelet repository. uninstall.sh has the
# same copy. Keep them in step. Requires detect_init.sh. Runs as root.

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
