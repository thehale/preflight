#!/usr/bin/env bash
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# Usage: eval "$(preflight init -- "$@")"

check() {
	preflight begin "$1" "$2" || return
	! (eval "$2") 2>&1 | preflight watch
	set -- "${PIPESTATUS[@]}"
	preflight end "$(($1 ? $1 : $2))"
	__preflight_rethrow "$@"
}

__preflight_rethrow() {
	if [[ " $* " == *" 130 "* ]]; then
		kill -INT $$
	fi
}

skip() {
	preflight skip "$@"
}

trap 'preflight finish "$?"; exit "$?"' EXIT
