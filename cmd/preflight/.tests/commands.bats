#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

setup_file() {
	build
}

setup() {
	isolate
	cd "${BATS_TEST_TMPDIR:?}"
}

@test "preflight --version prints the version a plain build carries" {
	run preflight --version

	[ "$status" -eq 0 ]
	[ "$output" == "dev" ]
}

@test "preflight version prints the version as --version does" {
	run preflight version

	[ "$status" -eq 0 ]
	[ "$output" == "dev" ]
}

@test "preflight with no command prints its help and succeeds" {
	run --separate-stderr preflight

	[ "$status" -eq 0 ]
	[[ "$output" == *"preflight run FILE"* ]]
	[[ "$output" == *"preflight check NAME COMMAND"* ]]
	[[ "$output" == *"examples:"* ]]
	[[ "$output" == *"#!/usr/bin/env preflight"$'\n'*'check "Lint" "bin/lint"'* ]]
}

@test "--help on a command prints that command's usage and succeeds" {
	run --separate-stderr preflight check --help

	[ "$status" -eq 0 ]
	[ "$output" == "usage: preflight check NAME COMMAND [--fix COMMAND] [--remote DESTINATION [--remote-setup COMMAND]]" ]
}

@test "an unknown command names the way to list them, and exits 2" {
	run --separate-stderr preflight chekc

	[ "$status" -eq 2 ]
	[ "$output" == "" ]
	[[ "$stderr" == *"run preflight help"* ]]
}

@test "a misused command exits 2, and a run that cannot record a row exits 1" {
	run --separate-stderr preflight check "Only a name"
	[ "$status" -eq 2 ]
	[[ "$stderr" == *"usage: preflight check"* ]]

	PREFLIGHT_GROUP="$BATS_TEST_TMPDIR/missing" run --separate-stderr preflight check "Lost" "true"
	[ "$status" -eq 1 ]
}
