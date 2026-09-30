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

@test "a group summarizes the script it ran" {
	write inner 'check "Inner" "true"'
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"Outer"* ]]
	[[ "$output" == *"Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
}

@test "indents a group's checks under it" {
	write inner 'check "Inner" "true"'
	write script 'group "Outer" "./inner"'

	run ./script

	[[ "$(uncoloured)" == *"PASS 0 Outer"* ]]
	[[ "$(uncoloured)" == *"PASS 0   Inner"* ]]
}

@test "nests groups at their depth" {
	write innermost 'check "Innermost" "true"'
	write inner 'group "Inner" "./innermost"'
	write script 'group "Outer" "./inner"'

	run ./script

	[[ "$(uncoloured)" == *"PASS 0     Innermost"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
}

@test "a failing check fails the group above it" {
	write inner 'check "Inner" "false"'
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 1 ]
	[ "$(uncoloured | grep -c "^FAIL")" -eq 2 ]
}

@test "a group that dies without checks still fails" {
	printf '#!/usr/bin/env bash\nexit 9\n' >inner
	chmod +x inner
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 9 Outer"* ]]
}

@test "a group whose checks all skipped reports SKIP" {
	write inner 'skip "Inner" "Needs a Mac."'
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"SKIP 0 Outer"* ]]
}

@test "a script run by a check keeps a summary of its own" {
	write inner 'check "Inner" "true"'
	write script 'check "Outer" "./inner"'

	run ./script

	[ "$status" -eq 0 ]
	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
}

@test "a script a group's script runs outside a check keeps a summary of its own" {
	write grandchild 'check "Grandchild" "true"'
	write child './grandchild; check "Child" "true"'
	write script 'group "Outer" "./child"'

	run ./script

	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
	[[ "$(uncoloured)" == *"PASS 0   Child"* ]]
	[[ "$(uncoloured)" != *"PASS 0   Grandchild"* ]]
}

@test "a script started in the background cannot take a group meant for another" {
	write rogue 'check "Rogue" "true"'
	printf '#!/usr/bin/env bash\nsleep 0.6\neval "$(preflight init -- "$@")"\nskip "Child" "Needs a Mac."\n' >child
	chmod +x child
	write script '(sleep 0.2; ./rogue >/dev/null) & group "Outer" "./child"; wait'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"SKIP -   Child"* ]]
	[[ "$(uncoloured)" != *"Rogue"* ]]
}

@test "a script of another name keeps a run of its own" {
	printf '#!/usr/bin/env bash\neval "$(preflight init --name setup -- "$@")"\ncheck "Inner" "true"\n' >inner
	chmod +x inner
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
}

@test "hands the script the arguments preflight does not take" {
	write script 'echo "args: $*"; check "Yes" "true"'

	run ./script --fix --verbose "two words" --skips-are-failures

	[[ "$output" == *"args: --fix two words"* ]]
}

@test "a skip fails a run told skips are failures" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}

@test "a run told skips are failures still passes with nothing skipped" {
	write script 'check "Ran" "true"'

	run ./script --skips-are-failures

	[ "$status" -eq 0 ]
	[[ "$output" == *"All checks passed"* ]]
}

@test "a real failure outranks a skip in a run told skips are failures" {
	write script 'check "Broke" "false"; skip "Later" "Needs a Mac."'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Some checks failed"* ]]
}

@test "a nested script takes its settings from the run it joined" {
	write inner 'skip "Inner" "Needs a Mac."'
	write script 'group "Outer" "./inner --verbose"'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}

@test "saves each check's output to a file" {
	write script 'check "Talks" "echo out; echo err >&2"'

	run ./script

	[ "$(cat preflight-*/001-talks/log)" == "$(printf 'out\nerr')" ]
	[[ "$output" == *"Each check's output is in "*"preflight-"* ]]
}

@test "runs a check locally where its destination is unset" {
	write script 'check "Far" "echo ran here" --remote macos --remote-setup "false"'

	PREFLIGHT_REMOTE_MACOS=" " run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"ran here"* ]]
}

@test "runs a group locally where its destination is unset" {
	write inner 'check "Inner" "true"'
	write script 'group "Far" "./inner" --remote macos'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0   Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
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

@test "an interrupt stops the script during a check given --remote" {
	write script 'check "Slow" "sleep 5" --remote nowhere; check "After" "echo AFTER"'

	set -m
	./script >out 2>&1 &
	local running=$!
	sleep 1
	kill -INT -- "-$running"
	local code=0
	wait "$running" || code=$?

	[ "$code" -eq 130 ]
	[[ "$(cat out)" != *"AFTER"* ]]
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
	write script 'check "Talks" "echo hello" >/dev/full
check "Talks too" "echo hello" --remote unset >/dev/full'

	run ./script

	[ "$status" -eq 1 ]
	[ "$(grep -c "^FAIL 2" <<<"$(uncoloured)")" -eq 2 ]
}

@test "a fresh bash fails a pipeline as the script's own shell does" {
	write script 'check "Here" "false | true"; check "Fresh" "false | true" --remote unset'

	run ./script

	[[ "$(uncoloured)" == *"FAIL 1 Here"* ]]
	[[ "$(uncoloured)" == *"FAIL 1 Fresh"* ]]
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

@test "a failing group does not stop the script" {
	write inner 'check "Inner" "false"'
	write script 'group "Outer" "./inner"; check "After" "true"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"PASS 0 After"* ]]
}

@test "a script without eval gets the same run from the public commands" {
	plain plain 'preflight check "No" "false"; preflight skip "Later" "Needs a Mac."'
	write script 'group "Outer" "./plain --verbose"'

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 1   No"* ]]
	[[ "$(uncoloured)" == *"SKIP -   Later"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
}
