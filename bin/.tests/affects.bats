#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	AFFECTS="$BATS_TEST_DIRNAME/../affects"
	export CI_CHANGED_FILES="$BATS_TEST_TMPDIR/changes"
	printf 'README.md\n' >"$CI_CHANGED_FILES"
}

@test "affects a scope a changed file is in" {
	"$AFFECTS" markdown
}

@test "affects nothing in a scope no changed file is in" {
	! "$AFFECTS" go
}

@test "affects any of the scopes it names" {
	"$AFFECTS" go markdown
}

@test "affects every scope when no change is listed" {
	unset CI_CHANGED_FILES

	"$AFFECTS" go
}
