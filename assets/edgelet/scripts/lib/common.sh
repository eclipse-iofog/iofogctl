#!/bin/sh
# Shared helpers for potctl edgelet install scripts.

# The caller can have another umask, and all users could then change the files.
umask 022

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
	install_file 755 "$_pin_tmp" "$_script"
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

# edgelet_as_root runs the edgelet command. sudo has its own search path, so it
# gets the full path.
edgelet_as_root() {
	maybe_sudo "$(command -v edgelet || echo edgelet)" "$@"
}

# install_file MODE SOURCE DEST. Not every host has the install command.
install_file() {
	maybe_sudo cp "$2" "$3.new" \
		&& maybe_sudo chmod "$1" "$3.new" \
		&& maybe_sudo mv -f "$3.new" "$3"
}
