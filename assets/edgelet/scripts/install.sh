#!/bin/sh
# install.sh — Edgelet installer (potctl chunked fork; upstream parity for upgrade/rollback)
#
# Usage:
#   sudo ./install.sh --version=v1.0.0-rc.8
#   sudo ./install.sh --airgap --bin-path=/path/to/edgelet-linux-amd64 --version=v1.0.0-rc.8
#   sudo ./install.sh --upgrade --version=v1.0.0-rc.8
#   sudo ./install.sh --rollback
#
# potctl deploy uses --skip-config and --skip-start (config/start handled by iofogctl/potctl).

set -e
set -x

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
. "$SCRIPT_DIR/lib/common.sh"
. "$SCRIPT_DIR/lib/paths.sh"
. "$SCRIPT_DIR/lib/receipt.sh"
. "$SCRIPT_DIR/lib/binary.sh"
. "$SCRIPT_DIR/lib/service.sh"
. "$SCRIPT_DIR/lib/init-service.sh"
. "$SCRIPT_DIR/lib/init-layout.sh"
. "$SCRIPT_DIR/lib/embed.sh"
. "$SCRIPT_DIR/lib/container_engine.sh"

EDGELET_VERSION="${EDGELET_VERSION:-latest}"
CONTAINER_ENGINE=""
ACTION="install"
AIRGAP=false
BIN_PATH=""
FORCE_CONFIG=false
WITH_SAMPLE_CA=false
ARCH_OVERRIDE=""
CHECKSUM_FILE=""
EXPECTED_SHA256=""
SKIP_CONFIG=false
SKIP_START=false
DRAIN=false

for arg in "$@"; do
	case "${arg}" in
		--version=*) EDGELET_VERSION="${arg#*=}" ;;
		--arch=*) ARCH_OVERRIDE="${arg#*=}" ;;
		--container-engine=*) CONTAINER_ENGINE="${arg#*=}" ;;
		--bin-path=*) BIN_PATH="${arg#*=}" ;;
		--checksum-path=*) CHECKSUM_FILE="${arg#*=}" ;;
		--expected-sha256=*) EXPECTED_SHA256="${arg#*=}" ;;
		--airgap) AIRGAP=true ;;
		--upgrade) ACTION="upgrade" ;;
		--rollback) ACTION="rollback" ;;
		--force-config) FORCE_CONFIG=true ;;
		--with-sample-ca) WITH_SAMPLE_CA=true ;;
		--skip-config) SKIP_CONFIG=true ;;
		--skip-start) SKIP_START=true ;;
		--drain) DRAIN=true ;;
		--help|-h)
			echo "Usage: $0 [--version=VERSION] [--arch=ARCH] [--container-engine=ENGINE]"
			echo "       [--airgap] [--bin-path=PATH] [--upgrade] [--rollback] [--drain]"
			echo "       --drain stops all microservices before the binary is replaced"
			echo "       [--skip-config] [--skip-start]  # potctl internal"
			exit 0
			;;
		*) die "Unknown option: ${arg}" ;;
	esac
done

EDGELET_DETECT_SOURCED=1
. "$SCRIPT_DIR/detect_init.sh"
init

OS="$EDGELET_OS"
ARCH="${ARCH_OVERRIDE:-$EDGELET_ARCH}"
init_platform_paths "$OS"
BINARY_PATH="$(binary_path_for_os "$OS")"

# An installed node keeps its engine unless --container-engine names another.
NODE_ENGINE=""
[ ! -f "$BINARY_PATH" ] || NODE_ENGINE=$(node_container_engine)
[ -n "$CONTAINER_ENGINE" ] || CONTAINER_ENGINE="$NODE_ENGINE"
[ -n "$CONTAINER_ENGINE" ] || CONTAINER_ENGINE=$(default_container_engine_for_os "$OS")
case "$CONTAINER_ENGINE" in
	edgelet)
		[ "$OS" = "linux" ] || die "containerEngine=edgelet is linux-only"
		;;
	docker|podman) ;;
	*) die "Invalid --container-engine (use edgelet, docker, or podman)" ;;
esac

if [ "$OS" != "windows" ]; then
	[ "$(id -u)" -eq 0 ] || die "Must be run as root. Try: sudo $0 $*"
fi

INIT="${INIT_SYSTEM:-unknown}"

# in_memory DIR: the files in DIR are gone after a reboot. DIR may not exist yet.
in_memory() {
	_path="$1"
	while [ ! -d "$_path" ]; do _path=$(dirname "$_path"); done
	_path=$(cd "$_path" && pwd -P)
	awk -v path="$_path/" '
		{ mount = $2; sub(/\/$/, "", mount) }
		index(path, mount "/") == 1 && length(mount) >= best { best = length(mount); type = $3 }
		END { exit !(type == "tmpfs" || type == "ramfs") }
	' /proc/mounts
}

if [ "$OS" = "linux" ] && [ "$ACTION" != "rollback" ]; then
	[ "$INIT" != "unknown" ] || die "No supported init system found. Use systemd, procd, openrc, sysvinit, busybox, upstart, s6, or runit."
	if in_memory /var/lib/edgelet; then
		# OpenWrt keeps /var in memory.
		_msg="/var/lib/edgelet is in memory. Its database, images, and volumes are lost at each reboot. Mount a disk at /var/lib/edgelet and /var/lib/edgelet-containerd first."
		if [ "$INIT" = procd ] && [ ! -f "$BINARY_PATH" ]; then die "$_msg"; fi
		info "WARNING: ${_msg}"
	fi
fi

info "OS: ${OS}  Arch: ${ARCH}  Init: ${INIT}  Engine: ${CONTAINER_ENGINE}  Action: ${ACTION}"

# The script runs the new binary before it installs it, and /tmp can be noexec.
# Edgelet's own directory never is.
TMPDIR=""
if [ "$OS" = "linux" ] && mkdir -p /var/lib/edgelet 2>/dev/null; then
	# A run that was killed leaves its directory behind.
	find /var/lib/edgelet -maxdepth 1 -name '.install.*' -mtime +0 -exec rm -rf {} + 2>/dev/null || true
	TMPDIR=$(mktemp -d /var/lib/edgelet/.install.XXXXXX 2>/dev/null) || TMPDIR=""
fi
[ -n "$TMPDIR" ] || TMPDIR=$(mktemp -d)
trap 'rm -rf "${TMPDIR}"' EXIT
# Also when the SSH session ends
trap 'exit 129' HUP
trap 'exit 143' TERM

if [ "$AIRGAP" = false ] && [ "$EDGELET_VERSION" = "latest" ] && [ "$ACTION" != "rollback" ] && [ -z "$BIN_PATH" ]; then
	EDGELET_VERSION=$(latest_release_tag) || exit 1
fi
info "Version: ${EDGELET_VERSION}"

_run_post_install() {
	if [ "$SKIP_START" = true ]; then
		info "Skipping daemon start (--skip-start); use start_edgelet.sh"
		return 0
	fi
	if [ "$OS" = "linux" ]; then
		EDGELET_INSTALL_MODE=native CONTAINER_ENGINE="$CONTAINER_ENGINE" \
			"$SCRIPT_DIR/install_init_units.sh"
		EDGELET_INSTALL_MODE=native CONTAINER_ENGINE="$CONTAINER_ENGINE" \
			"$SCRIPT_DIR/start_edgelet.sh"
	elif [ "$OS" = "darwin" ]; then
		"$SCRIPT_DIR/start_edgelet.sh"
	fi
}

if [ "$ACTION" = "rollback" ]; then
	[ -f "$PREVIOUS_FILE" ] || die "No ${PREVIOUS_FILE} found."
	_pv=$(kv_get "$PREVIOUS_FILE" "previous_version")
	_pos=$(kv_get "$PREVIOUS_FILE" "previous_os")
	_parch=$(kv_get "$PREVIOUS_FILE" "previous_arch")
	_peng=$(kv_get "$PREVIOUS_FILE" "previous_container_engine")
	_purl=$(kv_get "$PREVIOUS_FILE" "previous_download_url")
	_cfgbak=$(kv_get "$PREVIOUS_FILE" "config_backup_path")
	[ -n "$_pos" ] || _pos="$OS"
	[ -n "$_parch" ] || _parch="$ARCH"
	# The service must fit the configuration that is in place afterwards.
	_cfg="$CONFIG_FILE"
	if [ "$FORCE_CONFIG" != true ] && [ -f "$_cfgbak" ]; then
		_cfg="$_cfgbak"
	fi
	_cfg_eng=$(config_engine "$_cfg")
	CONTAINER_ENGINE="${_cfg_eng:-${_peng:-edgelet}}"
	EDGELET_VERSION="$_pv"
	_staged="${TMPDIR}/edgelet-bin"
	_cached=$(cached_binary_path "$_pv" "$_pos" "$_parch")
	if [ -n "$_cached" ]; then
		cp "$_cached" "$_staged"
	elif [ -n "$BIN_PATH" ]; then
		verify_binary_checksum "$BIN_PATH"
		cp "$BIN_PATH" "$_staged"
	elif [ "$AIRGAP" = true ]; then
		die "rollback with --airgap requires --bin-path or a cached binary"
	else
		# The recorded checksum is that of the binary this node ran.
		if [ -z "$EXPECTED_SHA256" ] && [ -z "$CHECKSUM_FILE" ]; then
			EXPECTED_SHA256=$(kv_get "$PREVIOUS_FILE" "previous_binary_sha256")
		fi
		download_binary "$_purl" "$_staged"
	fi
	replace_staged_edgelet_binary "$_staged"
	install_dirs_for_os "$OS"
	if [ "$FORCE_CONFIG" != true ] && [ -f "$_cfgbak" ]; then
		install_file 640 "$_cfgbak" "$CONFIG_FILE"
	fi
	_sha=$(sha256_file "$BINARY_PATH")
	"$SCRIPT_DIR/bundled.sh" || true
	stage_pending_install_receipt "$EDGELET_VERSION" "$_pos" "$_parch" "$CONTAINER_ENGINE" "$_purl" "$_sha" "rollback"
	if [ "$SKIP_START" = true ]; then
		info "Skipping daemon start (--skip-start); use start_edgelet.sh"
		exit 0
	fi
	_run_post_install
	commit_pending_install_receipt
	info "Rollback to ${EDGELET_VERSION} complete."
	exit 0
fi

if [ "$ACTION" = "upgrade" ]; then
	[ -f "$BINARY_PATH" ] || die "Edgelet not installed; run install first"
	[ -f "$RECEIPT_FILE" ] || die "Missing ${RECEIPT_FILE}"
	_cur_ver=$(kv_get "$RECEIPT_FILE" "installed_version")
	_cur_os=$(kv_get "$RECEIPT_FILE" "os")
	_cur_arch=$(kv_get "$RECEIPT_FILE" "arch")
	_cur_eng="$NODE_ENGINE"
	_cur_src=$(kv_get "$RECEIPT_FILE" "source_url")
	_cur_sha=$(kv_get "$RECEIPT_FILE" "binary_sha256")
	[ -n "$_cur_os" ] || _cur_os="$OS"
	[ -n "$_cur_arch" ] || _cur_arch="$ARCH"
	[ -n "$_cur_eng" ] || _cur_eng="$CONTAINER_ENGINE"
	if [ "$EDGELET_VERSION" = "latest" ] && [ -z "$BIN_PATH" ]; then
		EDGELET_VERSION=$(latest_release_tag) || exit 1
	fi
	_cfg_backup="${BACKUP_DIR}/config.yaml.$(date +%Y%m%d%H%M%S 2>/dev/null || date +%s)"
	cp "$CONFIG_FILE" "$_cfg_backup" 2>/dev/null || true
	_staged="${TMPDIR}/edgelet-bin"
	download_or_stage_binary "$_staged"
	_installed_sha=$(sha256_file "$BINARY_PATH")
	_prev_ver=$(kv_get "$PREVIOUS_FILE" "previous_version")
	# Keep the rollback point when this run repeats an upgrade that failed after
	# it replaced the binary, or installs the same binary again.
	_keep_previous=false
	if [ "$_prev_ver" = "$_cur_ver" ] && [ -n "$_cur_sha" ] && [ "$_installed_sha" != "$_cur_sha" ]; then
		_keep_previous=true
	elif [ -n "$_prev_ver" ] && [ "$_cur_eng" = "$CONTAINER_ENGINE" ] && [ "$(sha256_file "$_staged")" = "$_installed_sha" ]; then
		_keep_previous=true
	fi
	[ "$_keep_previous" = true ] || cache_binary "$_cur_ver" "$_cur_os" "$_cur_arch" "$BINARY_PATH"
	replace_staged_edgelet_binary "$_staged"
	# After the stop, so that a failed upgrade keeps the files that fit the last
	# rollback point. A rollback on the node uses them. The one in this script
	# writes the files that fit the version.
	if [ "$_keep_previous" = true ]; then
		[ "$OS" != "linux" ] || keep_two_service_files "$INIT" "$_prev_ver" "$(kv_get "$PREVIOUS_FILE" "previous_container_engine")"
	else
		[ "$OS" != "linux" ] || save_service_files "$INIT" "$_cur_ver" "$_cur_eng"
		write_previous_release "$_cur_ver" "$_cur_os" "$_cur_arch" "$_cur_eng" "$_cur_src" "$_cur_sha" "$_cfg_backup"
	fi
	install_dirs_for_os "$OS"
	_sha=$(sha256_file "$BINARY_PATH")
	_method="upgrade"
	[ "$AIRGAP" = true ] && _method="upgrade-airgap"
	"$SCRIPT_DIR/bundled.sh" || true
	stage_pending_install_receipt "$EDGELET_VERSION" "$OS" "$ARCH" "$CONTAINER_ENGINE" "$(compute_source_url)" "$_sha" "$_method"
	check_apparmor
	if [ "$SKIP_START" = true ]; then
		info "Skipping daemon start (--skip-start); use start_edgelet.sh"
		exit 0
	fi
	_run_post_install
	commit_pending_install_receipt
	info "Upgrade to ${EDGELET_VERSION} complete."
	exit 0
fi

# fresh install
if [ -f "$BINARY_PATH" ]; then
	_installed_cli=$(edgelet_cli_version)
	_installed_receipt=""
	# After an upgrade that failed halfway, the receipt names the earlier version.
	_receipt_sha=$(kv_get "$RECEIPT_FILE" "binary_sha256")
	if [ -z "$_receipt_sha" ] || [ "$_receipt_sha" = "$(sha256_file "$BINARY_PATH")" ]; then
		_installed_receipt=$(kv_get "$RECEIPT_FILE" "installed_version")
	fi
	if [ -n "$EDGELET_VERSION" ] && { [ "$_installed_cli" = "$EDGELET_VERSION" ] || [ "$_installed_receipt" = "$EDGELET_VERSION" ]; }; then
		info "Edgelet $EDGELET_VERSION already installed."
		"$SCRIPT_DIR/bundled.sh" || true
		exit 0
	fi
fi

_staged="${TMPDIR}/edgelet-bin"
download_or_stage_binary "$_staged"
install_dirs_for_os "$OS"
if [ -f "$BINARY_PATH" ]; then
	replace_staged_edgelet_binary "$_staged"
else
	install_binary_file "$_staged" "$BINARY_PATH"
	[ "$OS" != "linux" ] || drop_other_runtime "$(binary_embed_hash "$BINARY_PATH")"
fi
_sha=$(sha256_file "$BINARY_PATH")
_method="install"
[ "$AIRGAP" = true ] && _method="install-airgap"
maybe_sudo rm -f "$PENDING_RECEIPT_FILE"
write_install_receipt "$EDGELET_VERSION" "$OS" "$ARCH" "$CONTAINER_ENGINE" "$(compute_source_url)" "$_sha" "$_method"
"$SCRIPT_DIR/bundled.sh" || true
check_apparmor

if [ "$SKIP_START" = true ]; then
	info "Skipping daemon start (--skip-start); potctl will start after config materialization."
	exit 0
fi

_run_post_install
info "edgelet ${EDGELET_VERSION} installed (os=${OS} engine=${CONTAINER_ENGINE})."
