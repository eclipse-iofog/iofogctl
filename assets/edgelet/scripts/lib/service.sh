#!/bin/sh
# Init-system service stop/restart helpers (OTA parity with upstream edgelet install.sh).
# Requires lib/common.sh, lib/init-service.sh, lib/init-layout.sh and detect_init.sh.

# binary_uses_one_service is true when the edgelet service runs embedded
# containerd. Earlier versions need a second service, edgelet-containerd: in one
# service, each of their restarts would stop the microservices. v1.2.0-rc.1 is
# the only one of them that hands microservices over.
binary_uses_one_service() {
	[ -x "$1" ] || return 1
	_binary_info=$("$1" version --verbose 2>/dev/null) || return 1
	case "$_binary_info" in
		"edgelet v1.2.0-rc.1 "*) return 1 ;;
		*"  workload handover: yes"*) return 0 ;;
	esac
	return 1
}

# start_edgelet_containerd_unit starts the second service of an earlier version.
start_edgelet_containerd_unit() {
	info "Starting edgelet-containerd"
	case "$1" in
		systemd)
			maybe_sudo systemctl enable edgelet-containerd 2>/dev/null || true
			maybe_sudo systemctl reset-failed edgelet-containerd 2>/dev/null || true
			maybe_sudo systemctl start edgelet-containerd || true
			;;
		openrc)
			maybe_sudo rc-update add edgelet-containerd default 2>/dev/null || true
			maybe_sudo rc-service edgelet-containerd start || true
			;;
	esac
	[ "${EDGELET_START_NO_WAIT:-0}" = "1" ] || wait_edgelet_containerd_ready
}

edgelet_containerd_socket_ready() {
	_sock="/run/edgelet/containerd.sock"
	if [ ! -S "$_sock" ] && [ ! -S /var/run/edgelet/containerd.sock ]; then
		return 1
	fi
	[ -S "$_sock" ] || _sock="/var/run/edgelet/containerd.sock"
	_ctr=""
	if [ -x /var/lib/edgelet/data/current/bin/ctr ]; then
		_ctr=/var/lib/edgelet/data/current/bin/ctr
	elif command -v ctr >/dev/null 2>&1; then
		_ctr=ctr
	fi
	if [ -z "$_ctr" ]; then
		return 0
	fi
	"$_ctr" --address "$_sock" version >/dev/null 2>&1
}

# edgelet_containerd_unit_active checks the service that runs containerd.
edgelet_containerd_unit_active() {
	if ! has_containerd_service "${INIT_SYSTEM:-unknown}"; then
		edgelet_unit_active
		return
	fi
	case "$INIT_SYSTEM" in
		systemd) maybe_sudo systemctl is-active --quiet edgelet-containerd 2>/dev/null ;;
		openrc) maybe_sudo rc-service edgelet-containerd status >/dev/null 2>&1 ;;
	esac
}

# REMOTE BOOTSTRAP: Do not call from start_edgelet over SSH when potctl uses --no-wait.
# Potctl polls via probe_containerd_ready.sh with reconnecting SSH.

# With OpenRC, the exit code of status is 0 only for a started service. Stopped,
# starting and crashed services have other codes.
edgelet_unit_active() {
	case "${INIT_SYSTEM:-unknown}" in
		systemd)
			maybe_sudo systemctl is-active --quiet edgelet 2>/dev/null
			;;
		openrc)
			maybe_sudo rc-service edgelet status >/dev/null 2>&1
			;;
		*)
			return 0
			;;
	esac
}

wait_edgelet_containerd_ready() {
	_timeout="${EDGELET_CONTAINERD_READY_SEC:-150}"
	_interval="${EDGELET_CONTAINERD_POLL_SEC:-10}"
	_elapsed=0
	while [ "$_elapsed" -lt "$_timeout" ]; do
		if edgelet_containerd_unit_active && edgelet_containerd_socket_ready; then
			return 0
		fi
		info "waiting for containerd (${_elapsed}s / ${_timeout}s)"
		sleep "$_interval"
		_elapsed=$(( _elapsed + _interval ))
	done
	echo "ERROR: containerd not ready after ${_timeout}s" >&2
	return 1
}

# restart_embedded_containerd restarts the service that runs containerd.
restart_embedded_containerd() {
	info "Restarting containerd (may take up to 120s; do not interrupt)"
	if has_containerd_service "${INIT_SYSTEM:-unknown}"; then
		case "$INIT_SYSTEM" in
			systemd)
				maybe_sudo systemctl restart --no-block edgelet-containerd 2>/dev/null || \
					maybe_sudo systemctl restart edgelet-containerd 2>/dev/null || true
				;;
			openrc) maybe_sudo rc-service edgelet-containerd restart 2>/dev/null || true ;;
		esac
	else
		restart_edgelet_daemon_service
	fi
	if [ "${EDGELET_START_NO_WAIT:-0}" = "1" ]; then
		return 0
	fi
	wait_edgelet_containerd_ready
	info "containerd is ready"
}

# restart_edgelet_daemon_service also starts a stopped service.
restart_edgelet_daemon_service() {
	case "${INIT_SYSTEM:-unknown}" in
		systemd)
			maybe_sudo systemctl reset-failed edgelet 2>/dev/null || true
			maybe_sudo systemctl restart edgelet
			;;
		openrc)
			maybe_sudo rc-service edgelet restart 2>/dev/null || maybe_sudo rc-service edgelet start
			;;
		procd|sysvinit)
			maybe_sudo /etc/init.d/edgelet restart 2>/dev/null || maybe_sudo /etc/init.d/edgelet start
			;;
		upstart)
			maybe_sudo initctl restart edgelet 2>/dev/null || maybe_sudo initctl start edgelet
			;;
		busybox)
			maybe_sudo /etc/init.d/S99edgelet restart
			;;
		s6)
			_live=$(set +x; s6_live)
			if [ -d "${_live}/edgelet/supervise" ]; then
				maybe_sudo s6-svc -wD -T "${SERVICE_STOP_WAIT}000" -d "${_live}/edgelet" 2>/dev/null || true
				maybe_sudo s6-svc -u "${_live}/edgelet"
			else
				maybe_sudo s6-svscanctl -a "${_live}"
			fi
			;;
		runit)
			_live=$(set +x; runit_live)
			# runsvdir looks for new services every 5 s and starts them.
			if [ -d /etc/runit/edgelet/supervise ]; then
				maybe_sudo sv -w "${SERVICE_STOP_WAIT}" restart "${_live}/edgelet" >/dev/null 2>&1 \
					|| maybe_sudo sv up "${_live}/edgelet" >/dev/null 2>&1 || true
			fi
			;;
		*)
			echo "Error: cannot restart edgelet on init=${INIT_SYSTEM:-unknown}" >&2
			return 1
			;;
	esac
}

# check_service_started fails the deploy when no daemon runs.
check_service_started() {
	# Without a running init system, for example in an image build, nothing starts.
	[ -n "$(set +x; running_init)" ] || return 0
	_waited=0
	while [ -z "$(set +x; daemon_pids)" ]; do
		[ "$_waited" -lt 15 ] || die "The edgelet service is installed, but Edgelet does not run. See /var/log/edgelet and the log of the init system."
		sleep 1
		_waited=$((_waited + 1))
	done
}

# restart_edgelet_services restarts Edgelet with the service files that are
# installed: one service, or two with the embedded engine of an earlier version.
restart_edgelet_services() {
	_eng="${1:-${CONTAINER_ENGINE:-edgelet}}"
	if [ "$_eng" = "edgelet" ] && has_containerd_service "${INIT_SYSTEM:-unknown}"; then
		start_edgelet_containerd_unit "$INIT_SYSTEM"
	fi
	info "Restarting edgelet (containerEngine=${_eng})"
	restart_edgelet_daemon_service
}

edgelet_version_field() {
	_field="$1"
	edgelet --version 2>/dev/null | awk -v key="${_field}.version" -F': ' '$1 == key {print $2; exit}' | tr -d '[:space:]'
}

edgelet_cli_version() {
	edgelet_version_field cli
}

edgelet_daemon_version() {
	edgelet_version_field daemon
}
