#!/bin/sh
# One-shot: exit 0 if Edgelet runs with the container engine in $1. With the
# embedded engine this is its containerd, because an upgrade has to drain it or
# hand it over. The CLI sends this file as a command before the other scripts
# are on the host, so it must not source any of them.

if [ "$1" = "edgelet" ]; then
	_sock=/run/edgelet/containerd.sock
	[ -S "$_sock" ] || _sock=/var/run/edgelet/containerd.sock
	[ -S "$_sock" ] || exit 1
	_ctr=/var/lib/edgelet/data/current/bin/ctr
	[ -x "$_ctr" ] || exit 0
	"$_ctr" --address "$_sock" version >/dev/null 2>&1
elif command -v systemctl >/dev/null 2>&1 && [ -d /etc/systemd/system ]; then
	systemctl is-active --quiet edgelet 2>/dev/null
elif command -v rc-service >/dev/null 2>&1; then
	rc-service edgelet status >/dev/null 2>&1
else
	pgrep -f '[e]dgelet daemon' >/dev/null 2>&1
fi
