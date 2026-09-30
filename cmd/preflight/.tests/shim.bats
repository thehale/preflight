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

write() {
	printf '#!/usr/bin/env bash\nset -euo pipefail\neval "$(preflight init -- "$@")"\n%s\n' "$2" >"$1"
	chmod +x "$1"
}

@test "passes when every check passes" {
	write script 'check "Yes" "true"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"PASS"* ]]
	[[ "$output" == *"All checks passed"* ]]
}

@test "fails when a check fails, and keeps going" {
	write script 'check "No" "false"; check "Yes" "true"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 1 No"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Yes"* ]]
	[[ "$output" == *"Some checks failed"* ]]
}

@test "reports the exit code a check gave" {
	write script 'check "Nope" "exit 3"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3 Nope"* ]]
}

@test "runs a command without errexit, as the script's own shell would" {
	write script 'check "Carries on" "false; true"'

	run ./script

	[ "$status" -eq 0 ]
}

@test "runs a command where the script's functions are in reach" {
	write script 'greet() { echo "hello from a function"; }
check "Greets" "greet"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"hello from a function"* ]]
}

@test "leaves errexit on for the rest of the script" {
	write script 'check "No" "false"; false; check "Never" "true"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$output" != *"Never"* ]]
	[[ "$output" == *"stopped early, with exit code 1"* ]]
}

@test "a skip is neither a pass nor a failure" {
	write script 'skip "Later" "Needs a Mac."'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"SKIP"* ]]
	[[ "$output" == *"Needs a Mac."* ]]
}

@test "a run holding a skip does not claim everything passed" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" != *"All checks passed"* ]]
	[[ "$output" == *"No checks failed"* ]]
}

@test "keeps a skip to one row however long the reason" {
	write script 'skip "Later" "$(printf "one\ntwo")"'

	run ./script

	[ "$status" -eq 0 ]
	[ "$(grep -c "one two" <<<"$output")" -eq 1 ]
}

@test "prints no summary for a script that ran nothing" {
	write script 'true'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" != *"Summary"* ]]
}

@test "saves each check's output to a file" {
	write script 'check "Talks" "echo out; echo err >&2"'

	run ./script

	[ "$(cat preflight-*/001-talks/log)" == "$(printf 'out\nerr')" ]
	[[ "$output" == *"Each check's output is in "*"preflight-"* ]]
}

@test "an interrupt stops the script rather than only the check" {
	write script 'check "Slow" "sleep 5"; check "After" "echo AFTER"'

	set -m
	./script >out 2>&1 &
	local running=$!
	sleep 1
	kill -INT -- "-$running"
	local code=0
	wait "$running" || code=$?

	[ "$code" -eq 130 ]
	[[ "$(cat out)" != *"AFTER"* ]]
	[[ "$(sed 's/\x1b\[[0-9;]*m//g' out)" == *"FAIL "*" Slow"* ]]
}

@test "stopping preflight check stops the command it runs" {
	write script 'preflight check "Slow" "sleep 2; touch finished" & echo $! >checker; wait'

	./script >out 2>&1 &
	sleep 1
	kill -TERM "$(cat checker)"
	wait || true
	sleep 2

	[ ! -e finished ]
}

@test "a check whose output could not be saved fails" {
	[[ "$(uname)" == Linux ]] || skip "Needs a /dev/full that refuses writes."
	write script 'check "Talks" "echo hello" >/dev/full'

	run ./script

	[ "$status" -eq 1 ]
	[ "$(grep -c "^FAIL 2" <<<"$(uncoloured)")" -eq 1 ]
}

@test "a refused check runs nothing, even where errexit is off" {
	write script 'check "Slow" "touch ready; sleep 0.5; false" &
while [[ ! -e ready ]]; do sleep 0.01; done
check "Refused" "touch refused-ran; true" || true
wait || true'

	run ./script

	[ "$status" -eq 1 ]
	[ ! -e refused-ran ]
	[[ "$(uncoloured)" == *"FAIL 1 Slow"* ]]
}
