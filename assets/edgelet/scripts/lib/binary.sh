#!/bin/sh
# Binary download, verification, and install helpers.

# Host-side install.sh --upgrade has no potctl environment. The repo pinned
# at publish time (share dir flavor.env) wins over the Eclipse default.
# An explicit EDGELET_GITHUB_REPO from the caller still wins.
if [ -z "${EDGELET_GITHUB_REPO:-}" ] && [ -n "${SCRIPT_DIR:-}" ] && [ -f "${SCRIPT_DIR}/flavor.env" ]; then
	_pinned=$(grep '^EDGELET_GITHUB_REPO=' "${SCRIPT_DIR}/flavor.env" 2>/dev/null | head -1 | sed 's/^EDGELET_GITHUB_REPO=//')
	if [ -n "$_pinned" ]; then
		EDGELET_GITHUB_REPO="$_pinned"
	fi
fi
GITHUB_REPO="${EDGELET_GITHUB_REPO:-eclipse-iofog/edgelet}"

release_download_url() {
	_ver="$1"
	_os="$2"
	_arch="$3"
	echo "https://github.com/${GITHUB_REPO}/releases/download/${_ver}/$(binary_basename "$_os" "$_arch")"
}

# check_sum_in_file FILE SUMS NAME: SUMS has the checksum of FILE under NAME.
check_sum_in_file() {
	_want=$(awk -v name="$3" '$2 == name || $2 == "*" name { print $1; exit }' "$2")
	[ -n "$_want" ] || die "$2 has no checksum for $3"
	[ "$_want" = "$(sha256_file "$1")" ] || die "SHA256 mismatch: $3 is not the file that $2 names"
	info "SHA256 verified."
}

verify_binary_checksum() {
	_bin="$1"
	[ -f "$_bin" ] || die "Not a file: $_bin"
	if [ -n "$EXPECTED_SHA256" ]; then
		_sum=$(sha256_file "$_bin")
		[ "$_sum" = "$EXPECTED_SHA256" ] || die "SHA256 mismatch (expected $EXPECTED_SHA256 got $_sum)"
		info "SHA256 verified."
	elif [ -n "$CHECKSUM_FILE" ]; then
		[ -f "$CHECKSUM_FILE" ] || die "Not a file: $CHECKSUM_FILE"
		check_sum_in_file "$_bin" "$CHECKSUM_FILE" "$(basename "$_bin")"
	fi
}

# download_binary URL DEST downloads a release binary and checks it. The release
# has the checksums next to it.
download_binary() {
	info "Downloading $1 ..."
	curl -fsSL -o "$2" "$1" || die "Failed to download $1"
	if [ -n "$EXPECTED_SHA256" ]; then
		verify_binary_checksum "$2"
		return 0
	fi
	_sums="$CHECKSUM_FILE"
	if [ -z "$_sums" ]; then
		_sums="$2.sums"
		curl -fsSL -o "$_sums" "${1%/*}/SHA256SUMS" || die "Failed to download ${1%/*}/SHA256SUMS"
	fi
	[ -f "$_sums" ] || die "Not a file: $_sums"
	check_sum_in_file "$2" "$_sums" "${1##*/}"
}

download_or_stage_binary() {
	_dest="$1"
	if [ -n "$BIN_PATH" ]; then
		[ -f "$BIN_PATH" ] || die "Local binary not found: $BIN_PATH"
		verify_binary_checksum "$BIN_PATH"
		cp "$BIN_PATH" "$_dest"
		info "Using local binary: ${BIN_PATH}"
		return 0
	fi
	if [ "$AIRGAP" = true ]; then
		die "--airgap requires --bin-path"
	fi
	_url=$(release_download_url "$EDGELET_VERSION" "$OS" "$ARCH")
	download_binary "$_url" "$_dest"
}

compute_source_url() {
	if [ -n "$BIN_PATH" ]; then
		_real=$(cd "$(dirname "$BIN_PATH")" && pwd)/$(basename "$BIN_PATH")
		echo "file://${_real}"
	else
		release_download_url "$EDGELET_VERSION" "$OS" "$ARCH"
	fi
}

install_binary_file() {
	_src="$1"
	_dest="$2"
	_dir=$(dirname "$_dest")
	maybe_sudo mkdir -p "$_dir"
	install_file 755 "$_src" "$_dest"
	info "Installed ${_dest}"
}

# latest_release_tag prints the tag of the latest Edgelet release.
latest_release_tag() {
	_tag=$(curl -fsSL "https://api.github.com/repos/${GITHUB_REPO}/releases/latest" \
		| grep '"tag_name"' | head -1 | sed 's/.*"tag_name": *"\([^"]*\)".*/\1/')
	# The repository also has releases of other products, with their name in the tag.
	case "$_tag" in
		v[0-9]*) echo "$_tag" ;;
		"") die "Could not look up the latest release of ${GITHUB_REPO}. Try again, or use --version=vX.Y.Z" ;;
		*) die "The latest release is not an Edgelet release (${_tag}). Use --version=vX.Y.Z" ;;
	esac
}

stop_edgelet_daemon_desktop() {
	_os="$1"
	if pgrep -f '[e]dgelet daemon' >/dev/null 2>&1; then
		pkill -f '[e]dgelet daemon' 2>/dev/null || true
		sleep 1
		info "edgelet daemon stopped."
	fi
	case "${_os}" in
		darwin) rm -f /var/run/edgelet/edgelet.pid ;;
		windows) rm -f "$(windows_program_data_edgelet)/run/edgelet.pid" ;;
	esac
}
