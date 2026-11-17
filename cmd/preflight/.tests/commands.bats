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

@test "records whether each check passed, and keeps going after a failure" {
	plain script 'preflight check "No" "exit 3"; preflight check "Yes" "true"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3 No"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Yes"* ]]
	[[ "$output" == *"Some checks failed"* ]]
}

@test "preflight check runs its command in a fresh bash" {
	plain script 'greet() { echo hi; }
preflight check "Unexported" "greet"
export -f greet
preflight check "Exported" "greet"'

	run ./script

	[[ "$(uncoloured)" == *"FAIL 127 Unexported"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Exported"* ]]
}

@test "begin, watch and end run a command in the script's own shell" {
	plain script 'greet() { echo "hello from the script"; }
preflight begin "Greets" "greet"
greet 2>&1 | preflight watch
preflight end "${PIPESTATUS[0]}"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Greets"* ]]
	[ "$(cat preflight-*/001-greets/log)" == "hello from the script" ]
}

@test "preflight skip records a check this machine cannot run" {
	plain script 'preflight check "Ran" "true"; preflight skip "Later" "Needs a Mac."'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"SKIP - Later Needs a Mac."* ]]
	[[ "$output" == *"No checks failed"* ]]
}

@test "preflight group nests the rows of the script it runs" {
	plain inner 'preflight check "Inner" "false"'
	plain script 'preflight group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 1 Outer"* ]]
	[[ "$(uncoloured)" == *"FAIL 1   Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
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

@test "a script without eval exits with its run's code on its own" {
	plain script 'preflight check "Yes" "true"; preflight skip "Later" "Needs a Mac."'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}

@test "a run whose output is piped prints no color" {
	plain script 'preflight check "Yes" "true"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "a run on a terminal prints color unless NO_COLOR is set" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	plain inner 'preflight check "Yes" "true"'

	run script -qec ./inner /dev/null
	[[ "$output" == *$'\e[32mPASS'* ]]

	NO_COLOR=1 run script -qec ./inner /dev/null
	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "preflight with no command prints its help and succeeds" {
	run --separate-stderr preflight

	[ "$status" -eq 0 ]
	[[ "$output" == *"preflight check NAME COMMAND"* ]]
	[[ "$output" == *"examples:"* ]]
}

@test "--help on a command prints that command's usage and succeeds" {
	run --separate-stderr preflight check --help

	[ "$status" -eq 0 ]
	[ "$output" == "usage: preflight check NAME COMMAND [--remote DESTINATION] [--remote-setup COMMAND]" ]
}

@test "an unknown command names the way to list them, and exits 2" {
	run --separate-stderr preflight chekc

	[ "$status" -eq 2 ]
	[ "$output" == "" ]
	[[ "$stderr" == *"run preflight help"* ]]
}

@test "a row refused while another is open exits 1, and a misused command exits 2" {
	plain script 'preflight begin "One" "true"
preflight begin "Two" "true" || echo "refused with $?"
preflight end || echo "misused with $?"
preflight end 0'

	run ./script

	[[ "$output" == *"refused with 1"* ]]
	[[ "$output" == *"misused with 2"* ]]
}
