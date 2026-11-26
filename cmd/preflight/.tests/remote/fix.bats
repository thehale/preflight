#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a fix run brings a remote group's fixes into the working tree" {
	echo one >tracked
	echo bye >gone
	write inner 'check "Inner" "true" --fix "echo fixed >>tracked; rm gone; echo new >made"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ "$(cat tracked)" == "$(printf 'one\nfixed')" ]
	[ ! -e gone ]
	[ "$(cat made)" == "new" ]
	[ -z "$(git -C "$FAR" status --porcelain)" ]
	run ./script
	[ "$status" -eq 0 ]
}

@test "a remote check's fixer that exists only on the far side fixes the working tree" {
	echo messy >code
	printf '#!/bin/sh\necho tidy >code\n' >"$BATS_TEST_TMPDIR/tidy"
	chmod +x "$BATS_TEST_TMPDIR/tidy"
	write script "check \"Format\" \"grep -qx tidy code\" --fix \".git/farbin/tidy\" --remote localhost:$FAR --remote-setup \"mkdir -p .git/farbin && cp $BATS_TEST_TMPDIR/tidy .git/farbin/\""
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ ! -e .git/farbin ]
	[ "$(cat code)" == "tidy" ]
}

@test "remote fixes that clash with local edits fail the group and leave the working tree alone" {
	echo one >tracked
	write inner 'check "Inner" "true" --fix "echo far >tracked"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit
	echo local >tracked

	run ./script --fix

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 2 Far"* ]]
	[[ "$output" == *"do not apply here"* ]]
	[ "$(cat tracked)" == "local" ]
	grep -q '^+far$' "$TMPDIR"/preflight-*/001-far/fixes.patch
	[ -z "$(git -C "$FAR" status --porcelain)" ]
}

@test "each remote group's fixes land before the fixer after it runs" {
	echo a >one
	echo b >two
	write first 'check "Fix" "true" --fix "echo far >one"'
	write second 'check "Fix" "true" --fix "echo far >two"'
	write script "group \"First\" \"./first\" --remote localhost:$FAR
group \"Second\" \"./second\" --remote localhost:$FAR
check \"After\" \"true\" --fix \"cat one two >seen\""
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ "$(cat seen)" == "$(printf 'far\nfar')" ]
}

@test "a remote group with nothing to fix leaves the working tree alone" {
	write inner 'check "Inner" "true"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ -z "$(git status --porcelain)" ]
}
