#!/bin/sh
# Shared helpers for potctl edgelet install scripts.

die() { echo "ERROR: $1" >&2; exit 1; }
info() { echo ">>> $1"; }

edgelet_host_os() {
	case "${EDGELET_OS:-}" in
		darwin|windows|linux)
			echo "$EDGELET_OS"
			;;
		*)
			case "$(uname -s)" in
				Darwin) echo darwin ;;
				MINGW*|MSYS*|CYGWIN*) echo windows ;;
				*) echo linux ;;
			esac
			;;
	esac
}

is_desktop_container_host() {
	case "$(edgelet_host_os)" in
		darwin|windows) return 0 ;;
		*) return 1 ;;
	esac
}

# desktop_container_local is true for potctl local install of container edgelet on darwin/windows.
desktop_container_local() {
	[ "${LOCAL_INSTALL:-0}" = "1" ] \
		&& [ "${EDGELET_INSTALL_MODE:-native}" = "container" ] \
		&& is_desktop_container_host
}

# pin_install_repo writes the release repo into an install.sh. Edgelet replaces
# the script on the node with its own and keeps only this line.
pin_install_repo() {
	_script="$1"
	_repo="$2"
	_pin_tmp=$(mktemp)
	awk -v line="GITHUB_REPO=\"\${EDGELET_GITHUB_REPO:-${_repo}}\"" \
		'{ print } NR == 1 { print line }' "$_script" > "$_pin_tmp"
	maybe_sudo install -m 755 "$_pin_tmp" "$_script"
	rm -f "$_pin_tmp"
}

maybe_sudo() {
	if desktop_container_local; then
		"$@"
		return
	fi
	if [ "$(id -u)" -eq 0 ]; then
		"$@"
	else
		sudo "$@"
	fi
}
