#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	CHANGED="$BATS_TEST_DIRNAME/../changed"
	export CI_CHANGED_FILES="$BATS_TEST_TMPDIR/changes"
}

@test "lists the changed files of the language" {
	printf 'README.md\nbin/ci\nbin/check/gotest\n' >"$CI_CHANGED_FILES"

	[ "$("$CHANGED" bash)" = "$(printf 'bin/check/gotest\nbin/ci')" ]
}

@test "lists every file of the language when none of them changed" {
	printf 'README.md\n' >"$CI_CHANGED_FILES"

	[ "$("$CHANGED" bash)" = "$(cd "$BATS_TEST_DIRNAME/../../.." && filelike bash)" ]
}

@test "lists every file of the language when no change is listed" {
	unset CI_CHANGED_FILES

	[ "$("$CHANGED" markdown)" = "$(cd "$BATS_TEST_DIRNAME/../../.." && filelike markdown)" ]
}

@test "leaves out a changed file that no longer exists" {
	printf 'bin/deleted\nbin/check/gotest\n' >"$CI_CHANGED_FILES"

	[ "$("$CHANGED" bash)" = "bin/check/gotest" ]
}
