# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# shellcheck shell=bash

setup_file() {
	build
}

build() {
	go build -o "$BATS_FILE_TMPDIR/bin/preflight" "$(dirname "${BASH_SOURCE[0]}")/.."
}

setup() {
	isolate
	cd "${BATS_TEST_TMPDIR:?}" || return
}

isolate() {
	PATH="$BATS_FILE_TMPDIR/bin:$PATH"
	unset "${!PREFLIGHT_@}"
	export TMPDIR="$BATS_TEST_TMPDIR" TMP="$BATS_TEST_TMPDIR" TEMP="$BATS_TEST_TMPDIR"
}

write() {
	printf '#!/usr/bin/env preflight\n%s\n' "$2" >"$1"
	chmod +x "$1"
}

# shellcheck disable=SC2001,SC2154
uncoloured() {
	sed 's/\x1b\[[0-9;]*m//g' <<<"${1-$output}"
}

interruptible() {
	if [[ "$(uname)" == MINGW* ]]; then
		skip "Git Bash's kill cannot interrupt a native program, and a console's Ctrl-C cannot reach one over ssh."
	fi
}

interrupt() {
	local signal="$1" ready="$2"
	shift 2
	launch "$@"
	await "$ready"
	finish "$signal"
}

launch() {
	set -m
	"$@" >out 2>&1 &
	running=$!
}

await() {
	local files file
	read -ra files <<<"$1"
	for file in "${files[@]}"; do
		until [ -e "$file" ]; do
			sleep 0.1
		done
	done
}

# shellcheck disable=SC2034
finish() {
	kill "-$1" -- "-$running"
	code=0
	wait "$running" || code=$?
}
