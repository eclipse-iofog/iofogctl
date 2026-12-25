#!/bin/sh
# Replace the installed binary.
# Requires lib/common.sh, lib/binary.sh, lib/service.sh and lib/init-layout.sh.

# drop_other_runtime removes the data/current link if it belongs to another
# version than the new binary. With docker and podman, v1.1.5 and earlier start
# the runtime behind this link, whatever its version. Without the link they use
# their own.
drop_other_runtime() {
	[ "$CONTAINER_ENGINE" != "edgelet" ] && [ -n "$1" ] || return 0
	[ "$(installed_embed_hash)" = "$1" ] || maybe_sudo rm -f "$(edgelet_data_root)/data/current"
}

# refresh_selinux gives a new binary its label. Without it, Edgelet runs in the
# wrong SELinux domain and microservices lose their labels.
refresh_selinux() {
	[ -e /sys/fs/selinux/enforce ] || return 0
	command -v semodule >/dev/null 2>&1 || return 0
	maybe_sudo semodule -l 2>/dev/null | grep -q '^edgelet\([[:space:]]\|$\)' || return 0
	maybe_sudo "$BINARY_PATH" selinux install && return 0
	# An older version does not have the command.
	maybe_sudo restorecon "$BINARY_PATH" || info "WARNING: ${BINARY_PATH} has no SELinux label. Run: edgelet selinux install"
}

check_apparmor() {
	[ "$OS" = "linux" ] && [ "$CONTAINER_ENGINE" = "edgelet" ] || return 0
	if [ -d /sys/kernel/security/apparmor ] && [ ! -e /sbin/apparmor_parser ]; then
		info "WARNING: AppArmor is on, but apparmor_parser is missing, so microservices run without a profile. Install the package apparmor"
	fi
}

# replace_staged_edgelet_binary stops Edgelet and installs a staged thin binary.
# Microservices keep running when both binaries support it (see stop_for_replace).
# A drain that does not verify exits non-zero and replaces nothing.
replace_staged_edgelet_binary() {
	_staged="$1"
	[ -f "$_staged" ] || die "Staged binary missing: ${_staged}"
	chmod 755 "$_staged" || die "Cannot prepare staged binary: ${_staged}"
	if [ "$OS" = "linux" ]; then
		stop_for_replace "$INIT" "${NODE_ENGINE:-$CONTAINER_ENGINE}" "$CONTAINER_ENGINE" \
			"$BINARY_PATH" "$_staged" "$DRAIN"
		drop_other_runtime "$(binary_embed_hash "$_staged")"
	else
		stop_edgelet_daemon_desktop "$OS"
	fi
	install_binary_file "$_staged" "$BINARY_PATH"
	[ "$OS" != "linux" ] || refresh_selinux
}
