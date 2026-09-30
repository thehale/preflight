#!/usr/bin/env bash
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# Usage: eval "$(preflight init -- "$@")"

check() {
	if (($# > 2)); then
		preflight check "$@" || __preflight_fail "$?"
	else
		preflight begin "$1" "$2" || return
		! (eval "$2") 2>&1 | preflight watch
		set -- "${PIPESTATUS[@]}"
		preflight end "$(($1 ? $1 : $2))"
		__preflight_rethrow "$@"
	fi
}

__preflight_fail() {
	__preflight_rethrow "$1"
	return "$1"
}

__preflight_rethrow() {
	if [[ " $* " == *" 130 "* ]]; then
		kill -INT $$
	fi
}

group() {
	if (($# > 2)); then
		preflight group "$@" || __preflight_fail "$?"
	else
		__preflight_group="$RANDOM$RANDOM$RANDOM$RANDOM"
		PREFLIGHT_GROUP="$__preflight_group" preflight begin --group "$1" "$2" || return
		! (export PREFLIGHT_GROUP="$__preflight_group" && eval "$2")
		set -- "${PIPESTATUS[0]}"
		preflight end "$1"
		__preflight_rethrow "$1"
	fi
}

skip() {
	preflight skip "$@"
}

trap 'preflight finish "$?"; exit "$?"' EXIT
