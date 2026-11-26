#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a run whose output is piped prints no color" {
	write script 'check "Yes" "true"'

	run ./script

	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "a run on a terminal prints color unless NO_COLOR is set" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Yes" "true"'

	run script -qec ./inner /dev/null
	[[ "$output" == *$'\e[32mPASS'* ]]

	NO_COLOR=1 run script -qec ./inner /dev/null
	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "checks that run at once on a terminal get no input from it, and nothing stops them" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Raw" "script -qec true /dev/null"; check "Reads" "cat && [ ! -t 0 ]"'

	run timeout 30 script -qec ./inner /dev/null

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Raw"*"PASS 0 Reads"* ]]
}

@test "a check that runs alone on a terminal gets the terminal" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Fix" "true" --fix "[ -t 0 ] && stty -echo && stty echo"'

	run timeout 30 script -qec "./inner --fix" /dev/null
	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Fix"* ]]

	run timeout 30 script -qec 'preflight check "Bare" "[ -t 0 ] && stty -echo && stty echo"' /dev/null
	[ "$status" -eq 0 ]
}

@test "a terminal shows, under the check it waits on, what is done and what still runs" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Slow" "sleep 1"; check "Broken" "false"; check "Other" "sleep 2"'

	run script -qec ./inner /dev/null
	[[ "$(uncoloured)" == *"s · 1 of 3 done, 1 failed · running: Other"* ]]

	run ./inner
	[[ "$output" != *"running:"* ]]
}

@test "a terminal shows a failing check's output, and a passing one's only under --verbose" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Passes" "printf \"quiet %s\n\" pass"; check "Fails" "printf \"loud %s\n\" failure; false"'

	run script -qec ./inner /dev/null
	[[ "$output" == *"loud failure"* ]]
	[[ "$output" != *"quiet pass"* ]]

	run script -qec "./inner --verbose" /dev/null
	[[ "$output" == *"quiet pass"* ]]
}
