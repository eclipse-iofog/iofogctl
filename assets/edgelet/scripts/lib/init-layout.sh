#!/bin/sh
# Move a node to the single edgelet service, and back.
#
# Up to the two-service releases, containerd ran in its own service,
# edgelet-containerd. Now the edgelet service starts it. This is a copy of
# scripts/lib/init-layout.sh in the edgelet repository. Keep it in step.
# Requires lib/common.sh, lib/init-service.sh and SHARE_DIR (lib/paths.sh). Runs as root.

EDGELET_RUN_DIR="${EDGELET_RUN_DIR:-/run/edgelet}"

request_stop_intent() {
    mkdir -p "${EDGELET_RUN_DIR}"
    echo requested > "${EDGELET_RUN_DIR}/$1"
}

clear_stop_intents() {
    rm -f "${EDGELET_RUN_DIR}/drain-on-stop" "${EDGELET_RUN_DIR}/hand-over"
}

# binary_keeps_workloads is true when the binary can restart containerd
# without starting microservices a second time.
binary_keeps_workloads() {
    [ -x "$1" ] || return 1
    "$1" version --verbose 2>/dev/null | grep -q '^  workload handover: yes$'
}

# embedded_workloads_running looks at cgroups, not at containerd. It also sees
# containers that containerd no longer knows. Pause processes hold only the
# network of a stopped microservice, so they don't count.
embedded_workloads_running() {
    for _p in $(find /sys/fs/cgroup -path '*/k8s.io/*' -name cgroup.procs -exec cat {} + 2>/dev/null | sort -u); do
        _comm=$(cat "/proc/${_p}/comm" 2>/dev/null || true)
        [ -n "$_comm" ] && [ "$_comm" != pause ] && return 0
    done
    return 1
}

containerd_service_file() {
    case "$1" in
        systemd) echo /etc/systemd/system/edgelet-containerd.service ;;
        openrc) echo /etc/init.d/edgelet-containerd ;;
        *) echo "" ;;
    esac
}

has_containerd_service() {
    _csf=$(containerd_service_file "$1")
    [ -n "$_csf" ] && [ -f "$_csf" ]
}

stop_edgelet_containerd_unit() {
    info "Stopping edgelet-containerd"
    case "$1" in
        systemd)
            systemctl stop edgelet-containerd 2>/dev/null || true
            systemctl reset-failed edgelet-containerd 2>/dev/null || true
            ;;
        openrc) rc-service edgelet-containerd stop 2>/dev/null || true ;;
    esac
    wait_runtime_bootstrap_stopped
}

# wait_runtime_bootstrap_stopped gives a draining runtime-bootstrap the full stop
# budget, then kills it, as systemd does. The OpenRC script of v1.1.5 returns
# while it still runs.
wait_runtime_bootstrap_stopped() {
    _waited=0
    while pgrep -f '[e]dgelet runtime-bootstrap' >/dev/null 2>&1; do
        if [ "$_waited" -ge 120 ]; then
            info "runtime-bootstrap did not stop in 120s; killing it"
            pkill -KILL -f '[e]dgelet runtime-bootstrap' 2>/dev/null || true
            return 0
        fi
        sleep 1
        _waited=$((_waited + 1))
    done
}

# stop_stray_runtime_bootstrap stops the process that older installers started
# by hand on init systems without an edgelet-containerd service.
stop_stray_runtime_bootstrap() {
    _pids=$(pgrep -f '[e]dgelet runtime-bootstrap' 2>/dev/null || true)
    [ -n "$_pids" ] || return 0
    info "Stopping runtime-bootstrap"
    for _p in $_pids; do kill -TERM "$_p" 2>/dev/null || true; done
    wait_runtime_bootstrap_stopped
}

# retire_containerd_service stops and removes the second service.
# A runtime-bootstrap without hand-over support drains by itself when stopped.
retire_containerd_service() {
    if ! has_containerd_service "$1"; then
        [ "$1" = systemd ] || [ "$1" = openrc ] || stop_stray_runtime_bootstrap
        return 0
    fi
    stop_edgelet_containerd_unit "$1"
    case "$1" in
        systemd)
            systemctl disable edgelet-containerd 2>/dev/null || true
            rm -f /etc/systemd/system/edgelet-containerd.service \
                /etc/systemd/system/edgelet.service.d/edgelet.conf
            ;;
        openrc)
            rc-update del edgelet-containerd default 2>/dev/null || true
            rm -f /etc/init.d/edgelet-containerd
            ;;
    esac
    info "edgelet-containerd removed; the edgelet service now runs containerd."
    for _f in /etc/systemd/system/edgelet-containerd.service.d /etc/conf.d/edgelet-containerd; do
        [ ! -e "$_f" ] || info "WARNING: ${_f} no longer applies. Move its settings to the edgelet service."
    done
}

# drain_embedded_workloads stops and verifies all microservices while
# containerd is still up. Non-zero when some still run.
drain_embedded_workloads() {
    embedded_workloads_running || return 0
    info "Stopping microservices before the change"
    "$1" --quiet runtime drain --direct && return 0
    # A v1.1.5 node that recovers from a containerd crash still starts
    # microservices during the first drain.
    info "Some microservices are still running; trying once more"
    "$1" --quiet runtime drain --direct
}

# stop_left_containers stops microservices that containerd no longer knows, for
# example the second copies that v1.1.5 leaves after a containerd crash. A drain
# doesn't see them. Call it only after containerd has stopped.
stop_left_containers() {
    embedded_workloads_running || return 0
    binary_keeps_workloads "$1" || return 0
    info "Stopping microservices left without containerd"
    "$1" --quiet runtime reap-orphans --force || true
}

# stop_for_replace stops Edgelet before its binary is replaced.
#
# Microservices keep running when both binaries can hand them over. Otherwise
# they are drained first: an older binary would start each of them a second time.
#
# Arguments: init, engine in use, engine to install, installed binary, staged binary, drain (true|false)
stop_for_replace() {
    _init="$1" _from_eng="$2" _to_eng="$3" _from_bin="$4" _to_bin="$5" _drain="$6"
    if [ "$_from_eng" != edgelet ]; then
        stop_edgelet_service "$_init"
        return 0
    fi
    _from_keeps=true
    if ! binary_keeps_workloads "$_from_bin"; then
        _from_keeps=false
        _drain=true
    fi
    binary_keeps_workloads "$_to_bin" || _drain=true
    [ "$_to_eng" = edgelet ] || _drain=true

    clear_stop_intents
    if [ "$_drain" = true ]; then
        # An older daemon does not know the drain request, so drain from outside first.
        if [ "$_from_keeps" = false ]; then
            # The daemon would start drained microservices again. With two
            # services, containerd runs on without it, so stop the daemon first.
            _daemon_stopped=false
            if has_containerd_service "$_init"; then
                stop_edgelet_service "$_init"
                _daemon_stopped=true
            fi
            if ! drain_embedded_workloads "$_to_bin"; then
                [ "$_daemon_stopped" = false ] || start_edgelet_services "$_init" "$_from_eng" || true
                die "Microservices did not stop; nothing was changed. Try again, or reboot the host and try again."
            fi
        fi
        request_stop_intent drain-on-stop
    else
        request_stop_intent hand-over
    fi
    stop_edgelet_service "$_init"
    if has_containerd_service "$_init"; then
        stop_edgelet_containerd_unit "$_init"
    else
        stop_stray_runtime_bootstrap
    fi
    clear_stop_intents
    if [ "$_drain" = true ]; then
        stop_left_containers "$_to_bin"
        stop_left_containers "$_from_bin"
    fi
    if [ "$_drain" = true ] && embedded_workloads_running; then
        start_edgelet_services "$_init" "$_from_eng"
        die "Microservices are still running after the stop; the binary was not replaced."
    fi
}

# service_file_paths lists every file the installer may own for an init system.
service_file_paths() {
    echo /usr/libexec/edgelet/edgelet-shutdown
    case "$1" in
        systemd)
            echo /etc/systemd/system/edgelet.service
            echo /etc/systemd/system/edgelet-containerd.service
            for _d in docker podman edgelet; do
                echo "/etc/systemd/system/edgelet.service.d/${_d}.conf"
            done
            ;;
        openrc)
            echo /etc/init.d/edgelet
            echo /etc/init.d/edgelet-containerd
            echo /etc/init.d/edgelet-cgroup-prep
            ;;
        procd | sysvinit) echo /etc/init.d/edgelet ;;
        upstart) echo /etc/init/edgelet.conf ;;
        busybox) echo /etc/init.d/S99edgelet ;;
        s6)
            echo "$(s6_live)/edgelet/run"
            echo "$(s6_live)/edgelet/finish"
            ;;
        runit)
            echo /etc/runit/edgelet/run
            echo /etc/runit/edgelet/finish
            echo /etc/runit/edgelet/control/t
            ;;
    esac
}

edgelet_data_root() {
    if [ -n "${EDGELET_DATA_DIR:-}" ]; then
        echo "${EDGELET_DATA_DIR}"
        return 0
    fi
    echo "/var/lib/edgelet"
}

# embed_bundle_ready is true when dir has an executable fat runtime and the
# same companion files the extract path requires before it will run.
embed_bundle_ready() {
    _dir="$1"
    [ -n "$_dir" ] || return 1
    _fat="${_dir}/bin/edgelet"
    [ -f "$_fat" ] && [ -x "$_fat" ] || return 1
    _magic=$(od -An -tx1 -N 4 "$_fat" 2>/dev/null | tr -d ' \n' || true)
    [ "$_magic" = "7f454c46" ] || return 1
    [ -f "${_dir}/bin/containerd-shim-runc-v2" ] || return 1
    [ -f "${_dir}/bin/aux/xtables-legacy-multi" ] || return 1
    [ -f "${_dir}/bin/ip" ] || return 1
    [ -f "${_dir}/bin/busybox" ] || return 1
    [ -L "${_dir}/bin/aux/iptables" ] || return 1
    [ "$(readlink "${_dir}/bin/aux/iptables" 2>/dev/null || true)" = "xtables-legacy-multi" ]
}

# installed_embed_hash prints the ready data/current bundle hash, or nothing
# when the symlink is missing or the fat runtime is not ready.
installed_embed_hash() {
    _link="$(edgelet_data_root)/data/current"
    [ -L "$_link" ] || return 0
    _target=$(readlink "$_link" 2>/dev/null || true)
    [ -n "$_target" ] || return 0
    case "$_target" in
        /*) ;;
        *) _target="$(CDPATH= cd -- "$(dirname "$_link")" && pwd)/${_target}" ;;
    esac
    embed_bundle_ready "$_target" || return 0
    basename "$_target"
}

# binary_embed_hash reads embed hash from a linux thin binary (edgelet version --verbose).
binary_embed_hash() {
    _bin="$1"
    [ -x "$_bin" ] || return 0
    "$_bin" version --verbose 2>/dev/null \
        | sed -n 's/^  embed hash: //p' \
        | head -1
}

# retire_cgroup_prep removes the boot service of earlier versions. Edgelet
# prepares the cgroups of such hosts itself at each start.
retire_cgroup_prep() {
    rc-update del edgelet-cgroup-prep sysinit >/dev/null 2>&1 || true
    rm -f /etc/init.d/edgelet-cgroup-prep
}

previous_service_dir() { echo "${SHARE_DIR}/previous-service"; }

# keep_two_service_files saves the two service files that an older installer left.
# They fit the version before the installed one. Arguments: init, that version, its engine
keep_two_service_files() {
    has_containerd_service "$1" || return 0
    [ "$(cat "$(previous_service_dir)/version" 2>/dev/null)" = "$2" ] || save_service_files "$1" "$2" "$3"
}

# save_service_files keeps the current files for a rollback to the given version.
# Arguments: init, installed version, engine in use
save_service_files() {
    _save=$(previous_service_dir)
    rm -rf "$_save"
    mkdir -p "$_save"
    echo "$1" > "${_save}/init"
    echo "$2" > "${_save}/version"
    echo "$3" > "${_save}/engine"
    for _f in $(service_file_paths "$1"); do
        [ -f "$_f" ] || continue
        mkdir -p "${_save}$(dirname "$_f")"
        cp -p "$_f" "${_save}${_f}"
    done
}

# restore_service_files puts back the files of the version to roll back to.
# Non-zero when none fit. Arguments: init, version, its engine, engine in use
restore_service_files() {
    _save=$(previous_service_dir)
    if [ "$(cat "${_save}/init" 2>/dev/null)" != "$1" ] \
        || [ "$(cat "${_save}/version" 2>/dev/null)" != "$2" ] \
        || [ "$(cat "${_save}/engine" 2>/dev/null)" != "$3" ]; then
        # A two-service installer did the last upgrade. It saves nothing, but it
        # leaves its own service files, and those fit the version before.
        has_containerd_service "$1" && [ "$3" = "$4" ] || return 1
        info "Kept the service files of the previous version."
        return 0
    fi
    # The previous version can have had its service in another place.
    _saved=false
    for _f in $(service_file_paths "$1"); do
        case "$_f" in */edgelet-shutdown) continue ;; esac
        [ ! -f "${_save}${_f}" ] || _saved=true
    done
    [ "$_saved" = true ] || return 1
    for _f in $(service_file_paths "$1"); do
        if [ -f "${_save}${_f}" ]; then
            mkdir -p "$(dirname "$_f")"
            cp -p "${_save}${_f}" "$_f"
        else
            rm -f "$_f"
        fi
    done
    info "Restored the service files of the previous version."
}

# start_edgelet_services starts the installed service files, one service or two.
start_edgelet_services() {
    case "$1" in
        systemd)
            systemctl daemon-reload
            if [ "$2" = edgelet ] && has_containerd_service systemd; then
                systemctl enable edgelet-containerd 2>/dev/null || true
                systemctl start edgelet-containerd
            fi
            systemctl enable edgelet 2>/dev/null || true
            systemctl reset-failed edgelet 2>/dev/null || true
            systemctl start edgelet
            ;;
        openrc)
            if [ "$2" = edgelet ] && has_containerd_service openrc; then
                rc-update add edgelet-containerd default 2>/dev/null || true
                rc-service edgelet-containerd start
            fi
            # A rollback puts it back for a version that had it.
            if [ -f /etc/init.d/edgelet-cgroup-prep ]; then
                rc-update add edgelet-cgroup-prep sysinit 2>/dev/null || true
            fi
            rc-update add edgelet default 2>/dev/null || true
            rc-service edgelet start
            ;;
        procd | sysvinit) /etc/init.d/edgelet start ;;
        upstart)
            initctl reload-configuration 2>/dev/null || true
            initctl start edgelet
            ;;
        busybox) /etc/init.d/S99edgelet start ;;
        s6) s6-svc -u "$(s6_live)/edgelet" 2>/dev/null || true ;;
        runit) sv up "$(runit_live)/edgelet" >/dev/null 2>&1 || true ;;
    esac
}
