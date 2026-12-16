#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "stopping preflight during setup runs no command after it" {
	git commit --quiet --allow-empty -m "Empty"
	preflight remote --setup "touch $BATS_TEST_TMPDIR/setting-up; sleep 2" "localhost:$FAR" -- touch ran >/dev/null 2>&1 &
	local relay=$!
	await "$BATS_TEST_TMPDIR/setting-up"

	kill -TERM "$relay"
	wait "$relay" || true
	sleep 2

	[ ! -e "$FAR/ran" ]
}

@test "stopping preflight while it waits its turn runs nothing" {
	git commit --quiet --allow-empty -m "Empty"
	preflight remote --setup "touch $BATS_TEST_TMPDIR/setting-up; sleep 2" "localhost:$FAR" -- true >/dev/null 2>&1 &
	local first=$!
	await "$BATS_TEST_TMPDIR/setting-up"
	preflight remote "localhost:$FAR" -- touch ran >waiting 2>&1 &
	local second=$!
	until grep -q "Waiting for another run" waiting; do
		sleep 0.1
	done

	kill -INT "$second"
	wait "$second" || true
	wait "$first"

	[[ "$(cat waiting)" == *"Waiting for another run"* ]]
	[ ! -e "$FAR/ran" ]
}

@test "preflight remote hands the command its input" {
	git commit --quiet --allow-empty -m "Empty"

	run bash -c "printf hello | preflight remote localhost:$FAR -- cat"

	[ "$status" -eq 0 ]
	[ "$output" == "hello" ]
}

@test "Ctrl-C during a remote group stops the run here" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to type Ctrl-C."
	write inner "check \"Slow\" \"touch $BATS_TEST_TMPDIR/slow; sleep 5\""
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR; check \"After\" \"true\""
	commit

	run bash -c "{ until [ -e $BATS_TEST_TMPDIR/slow ]; do sleep 0.1; done; printf '\\003'; sleep 5; } | script -qec ./script /dev/null"

	[[ "$output" != *"==> After"* ]]
	[[ "$output" == *"Ctrl-C stopped the run"* ]]
}
