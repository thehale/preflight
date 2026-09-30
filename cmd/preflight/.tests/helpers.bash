# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# shellcheck shell=bash

build() {
	go build -o "$BATS_FILE_TMPDIR/bin/preflight" "$(dirname "${BASH_SOURCE[0]}")/.."
}

isolate() {
	PATH="$BATS_FILE_TMPDIR/bin:$PATH"
	unset "${!PREFLIGHT_@}"
	export TMPDIR="$BATS_TEST_TMPDIR" TMP="$BATS_TEST_TMPDIR" TEMP="$BATS_TEST_TMPDIR"
}

plain() {
	cat >"$1" <<-'SCRIPT'
		#!/usr/bin/env bash
		set -euo pipefail
		PREFLIGHT_SESSION="$(preflight start "$@")"
		export PREFLIGHT_SESSION
		trap 'preflight finish "$?"; exit "$?"' EXIT
	SCRIPT
	printf '%s\n' "$2" >>"$1"
	chmod +x "$1"
}

# shellcheck disable=SC2001,SC2154
uncoloured() {
	sed 's/\x1b\[[0-9;]*m//g' <<<"$output"
}
