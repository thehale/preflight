#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a skip is neither a pass nor a failure" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"SKIP - Later Needs a Mac."* ]]
	[[ "$output" != *"All checks passed"* ]]
	[[ "$output" == *"No checks failed"* ]]
}

@test "keeps a skip to one row however long the reason" {
	write script 'skip "Later" "$(printf "one\ntwo")"'

	run ./script

	[ "$(grep -c "one two" <<<"$output")" -eq 1 ]
}

@test "a skip fails a run told skips are failures, and nothing else does" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'
	write passing 'check "Ran" "true"'

	run ./script --skips-are-failures
	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]

	run ./passing --skips-are-failures
	[ "$status" -eq 0 ]
}

@test "prints no summary for a script that declared nothing" {
	write script 'true'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" != *"Summary"* ]]
}

@test "hands the script every argument, its own flags included" {
	write script 'echo "args: $*"; check "Yes" "true"'

	run ./script --fix --verbose "two words" --skips-are-failures

	[[ "$output" == *"args: --fix --verbose two words --skips-are-failures"* ]]
}

@test "keeps each check's output in a folder the summary names when a check fails" {
	write script 'check "Talks" "echo out; echo err >&2; false"'

	run ./script

	[ "$(cat preflight-*/001-talks/log)" == "$(printf 'out\nerr')" ]
	[[ "$output" == *"Each check's output is in "*"preflight-"* ]]
}

@test "removes the run's folder when the run passes, and names none" {
	write script 'check "Talks" "echo out"; skip "Later" "Needs a Mac."'

	run ./script
	[ "$status" -eq 0 ]
	[[ "$output" != *"output is in"* ]]

	run preflight check "Bare" "true"
	[ "$status" -eq 0 ]
	[[ "$output" != *"output is in"* ]]

	[ -z "$(ls -d preflight-* 2>/dev/null)" ]
}

@test "keeps the run's folder when a bare check fails or skips fail the run" {
	write script 'skip "Later" "Needs a Mac."'

	run preflight check "Bare" "false"
	run ./script --skips-are-failures

	[ "$(ls -d preflight-* | wc -l)" -eq 2 ]
}

@test "--fix runs only the fix commands, one at a time in the order declared" {
	write script 'group "Bash" <<'"'"'BASH'"'"'
	check "First" "echo check" \
		--fix "sleep 0.3; echo first >>order"
	check "Unfixable" "touch unfixable"
BASH
skip "Later" "Needs a Mac."
check "Second" "echo check" --fix "echo second >>order; exit 2"
check "Third" "echo check" --fix "echo third >>order"'

	run ./script --fix

	[ "$status" -eq 1 ]
	[ "$(cat order)" == "$(printf 'first\nsecond\nthird')" ]
	[ ! -e unfixable ]
	[[ "$(uncoloured)" == *"PASS 0   First sleep 0.3; echo first >>order"* ]]
	[[ "$(uncoloured)" == *"FAIL 2 Second"* ]]
	[[ "$output" != *"Unfixable"* ]]
	[[ "$output" != *"Later"* ]]
}
