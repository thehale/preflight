#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	BATSTEST="$BATS_TEST_DIRNAME/../batstest"
	DIR="$BATS_TEST_TMPDIR"
	export CI_CHANGED_FILES="$DIR/changes"
	make_suites
}

make_suites() {
	mkdir "$DIR/.tests"
	touch "$DIR/one" "$DIR/two"
	add_suite one
	add_suite two
	add_suite cli
}

add_suite() {
	printf '@test "%s" { true; }\n' "$1" >"$DIR/.tests/$1.bats"
}

@test "runs the suite of a changed script, and suites with no script" {
	printf '%s\n' "$DIR/one" >"$CI_CHANGED_FILES"

	run "$BATSTEST" "$DIR/.tests"

	[ "$status" -eq 0 ]
	[[ "$output" == *"ok 1 one"* ]]
	[[ "$output" == *"ok 1 cli"* ]]
	[[ "$output" != *"two"* ]]
}

@test "runs a changed suite" {
	printf '%s\n' "$DIR/.tests/two.bats" >"$CI_CHANGED_FILES"

	run "$BATSTEST" "$DIR/.tests"

	[[ "$output" == *"ok 1 two"* ]]
	[[ "$output" != *"ok 1 one"* ]]
}

@test "runs every suite when no change is listed" {
	unset CI_CHANGED_FILES

	run "$BATSTEST" "$DIR/.tests"

	[[ "$output" == *"ok 1 one"* ]]
	[[ "$output" == *"ok 1 two"* ]]
}
