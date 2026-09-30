#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

setup() {
	SCRIPT="$BATS_TEST_DIRNAME/../local-settings"
	cd "${BATS_TEST_TMPDIR:?}"
	echo "# example" >mise.local.toml.dist
}

@test "writes the settings from the example on first setup" {
	run "$SCRIPT"

	[ "$status" -eq 0 ]
	[ "$(cat mise.local.toml)" == "# example" ]
}

@test "leaves settings that already exist alone" {
	echo "# mine" >mise.local.toml

	run "$SCRIPT"

	[ "$status" -eq 0 ]
	[ "$(cat mise.local.toml)" == "# mine" ]
}
