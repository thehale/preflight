#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "preflight --version prints the version a plain build carries" {
	run preflight --version

	[ "$status" -eq 0 ]
	[ "$output" == "dev" ]
}

@test "preflight version prints the version as --version does" {
	run preflight version

	[ "$status" -eq 0 ]
	[ "$output" == "dev" ]
}

@test "preflight with no command prints its help and succeeds" {
	run --separate-stderr preflight

	[ "$status" -eq 0 ]
	[[ "$output" == *"preflight run FILE"* ]]
	[[ "$output" == *"preflight check NAME COMMAND"* ]]
	[[ "$output" == *"examples:"* ]]
	[[ "$output" == *"#!/usr/bin/env preflight"$'\n'*'check "Lint" "bin/lint"'* ]]
}

@test "--help on a command prints that command's usage and succeeds" {
	run --separate-stderr preflight check --help

	[ "$status" -eq 0 ]
	[ "$output" == "usage: preflight check NAME COMMAND [--fix COMMAND] [--remote DESTINATION [--remote-setup COMMAND]]" ]
}

@test "an unknown command names the way to list them, and exits 2" {
	run --separate-stderr preflight chekc

	[ "$status" -eq 2 ]
	[ "$output" == "" ]
	[[ "$stderr" == *"run preflight help"* ]]
}

@test "a misused command exits 2, and a run that cannot record a row exits 1" {
	run --separate-stderr preflight check "Only a name"
	[ "$status" -eq 2 ]
	[[ "$stderr" == *"usage: preflight check"* ]]

	PREFLIGHT_GROUP="$BATS_TEST_TMPDIR/missing" run --separate-stderr preflight check "Lost" "true"
	[ "$status" -eq 1 ]
}

@test "the shebang runs the script from any path" {
	mkdir bin
	write bin/ci 'check "Yes" "true"'

	run bin/ci
	[ "$status" -eq 0 ]

	run "$PWD/bin/ci"
	[ "$status" -eq 0 ]

	PATH="$PWD/bin:$PATH" run ci
	[ "$status" -eq 0 ]
}

@test "preflight run runs a script named without a slash" {
	write script 'check "Yes" "true"'

	run preflight run script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Yes"* ]]
}

@test "preflight check is the command even beside a file named check" {
	write check 'touch ran'

	run preflight check "Here" "echo the command"

	[ "$status" -eq 0 ]
	[ ! -e ran ]
}

@test "a bare check runs at once, prints its result and exits with its code" {
	run preflight check "Bare" "echo out; exit 5" --fix "touch fixed"

	[ "$status" -eq 5 ]
	[[ "$(uncoloured)" == *"==> Bare echo out; exit 5"* ]]
	[[ "$(uncoloured)" == *"FAIL 5 Bare echo out; exit 5"* ]]
	[[ "$output" != *"Summary"* ]]
	[ ! -e fixed ]
}

@test "a bare check runs with the environment and pipefail" {
	FOO=bar run preflight check "Env" 'echo "FOO=${FOO-unset}"; false | true'

	[ "$status" -eq 1 ]
	[[ "$output" == *"FOO=bar"* ]]
}

@test "a group or skip outside a run is misuse" {
	run --separate-stderr preflight group "Outer" "true"
	[ "$status" -eq 2 ]
	[[ "$stderr" == *"preflight run"* ]]

	run --separate-stderr preflight skip "Later" "Needs a Mac."
	[ "$status" -eq 2 ]
}

@test "a group given --remote needs a command" {
	write script 'group "Far" --remote somewhere <<'"'"'FAR'"'"'
	check "Inner" "true"
FAR'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$output" == *"usage: preflight group"* ]]
}

@test "runs a check and a group here where their destination is unset" {
	write inner 'check "Inner" "true"'
	write script 'check "Far" "echo ran here" --remote macos --remote-setup "false"
group "Group" "./inner" --remote macos'

	PREFLIGHT_REMOTE_MACOS=" " run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"ran here"* ]]
	[[ "$(uncoloured)" == *"PASS 0   Inner"* ]]
}
