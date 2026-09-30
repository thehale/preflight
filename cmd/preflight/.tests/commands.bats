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
