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
}
