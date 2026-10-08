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

@test "a script without eval exits with its run's code on its own" {
	plain script 'preflight check "Yes" "true"; preflight skip "Later" "Needs a Mac."'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}
