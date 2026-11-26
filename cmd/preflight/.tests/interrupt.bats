#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "Ctrl-C stops every check, still prints the summary, and dies of it" {
	interruptible
	write script 'check "Quick" "true"
check "Slow" "touch slow-started; sleep 5; touch slow"
check "Stubborn" "trap \"\" INT; touch stubborn-started; sleep 5; touch stubborn"
check "Own code" "trap \"exit 1\" INT; touch own-started; sleep 5"
check "After" "echo AFTER"'

	interrupt INT "slow-started stubborn-started own-started" ./script
	sleep 5

	[ "$code" -eq 130 ]
	[ ! -e slow ]
	[ ! -e stubborn ]
	[[ "$(uncoloured "$(cat out)")" == *"PASS 0 Quick"*"STOP 130 Slow"*"STOP 130 Stubborn"*"STOP 130 Own code"* ]]
	[[ "$(cat out)" == *"Ctrl-C stopped the run"* ]]
	[[ "$(cat out)" == *"Each check's output is in "* ]]
	[ -n "$(ls -d preflight-*)" ]
	[[ "$(cat out)" != *$'\n'"AFTER"* ]]
}

@test "Ctrl-C during a fix run leaves the fixers after it unrun" {
	interruptible
	write script 'check "Slow" "true" --fix "touch fixing; sleep 5"
check "Later" "true" --fix "touch later"'

	interrupt INT fixing ./script --fix

	[ "$code" -eq 130 ]
	[ ! -e later ]
	[[ "$(uncoloured "$(cat out)")" == *"STOP 130 Later"* ]]
}

@test "Ctrl-C while the script is collecting stops it" {
	interruptible
	write script 'touch collecting; sleep 5; check "Never" "touch ran"'

	interrupt INT collecting ./script

	[ "$code" -eq 130 ]
	[ ! -e ran ]
}
