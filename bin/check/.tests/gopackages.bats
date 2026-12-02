#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	GOPACKAGES="$BATS_TEST_DIRNAME/../gopackages"
	export CI_CHANGED_FILES="$BATS_TEST_TMPDIR/changes"
}

@test "lists a changed package and the packages that import it" {
	printf 'machine/machine.go\n' >"$CI_CHANGED_FILES"

	[ "$("$GOPACKAGES")" = "./cmd/preflight ./machine ./session" ]
}

@test "counts a changed file a package embeds as a change to that package" {
	printf 'internal/collect/prelude.bash\n' >"$CI_CHANGED_FILES"

	[[ " $("$GOPACKAGES") " == *" ./internal/collect "* ]]
}

@test "lists every package when the module changes" {
	printf 'go.mod\n' >"$CI_CHANGED_FILES"

	[ "$("$GOPACKAGES")" = "./..." ]
}

@test "lists every package when no package changes" {
	printf 'README.md\n' >"$CI_CHANGED_FILES"

	[ "$("$GOPACKAGES")" = "./..." ]
}

@test "lists every package when no change is listed" {
	unset CI_CHANGED_FILES

	[ "$("$GOPACKAGES")" = "./..." ]
}
