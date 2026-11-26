#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "passes when every check passes" {
	write script 'check "Yes" "true"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Yes true"* ]]
	[[ "$output" == *"All checks passed"* ]]
}

@test "fails when a check fails, keeps going, and reports the check's code" {
	write script 'check "No" "exit 3"; check "Yes" "true"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3 No"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Yes"* ]]
	[[ "$output" == *"Some checks failed"* ]]
}

@test "runs the checks at once" {
	write script 'check "Waits" "for _ in \$(seq 100); do [ -e ready ] && exit 0; sleep 0.05; done; exit 1"
check "Readies" "touch ready"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Waits"* ]]
}

@test "prints each check whole, in the order they were declared" {
	write script 'check "Slow" "echo slow one; sleep 0.5; echo slow two"
check "Fast" "echo fast"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"==> Slow "*"slow one"$'\n'"slow two"*"==> Fast "*"fast"*"Summary"* ]]
}

@test "titles the summary with the script's name" {
	write script 'check "Yes" "true"'

	run ./script

	[[ "$output" == *"==> ./script: Summary <=="* ]]
}

@test "names a check by its group's path while it runs, and nests it in the summary" {
	write script 'group "Bash" <<'"'"'BASH'"'"'
	check "Lint" "echo linted"
	group "Nested" <<'"'"'NESTED'"'"'
		check "Deep" "true"
NESTED
BASH
check "After" "true"'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"==> Bash: Lint echo linted"* ]]
	[[ "$(uncoloured)" == *"==> Bash: Nested: Deep true"* ]]
	[[ "$(uncoloured)" == *$'\nPASS 0 Bash ('*$'\nPASS 0   Lint echo linted ('*$'\nPASS 0   Nested ('*$'\nPASS 0     Deep true ('*$'\nPASS 0 After true ('* ]]
}

@test "a failing check fails every group above it" {
	write script 'group "Outer" <<'"'"'OUTER'"'"'
	group "Inner" <<'"'"'INNER'"'"'
		check "Breaks" "exit 4"
INNER
OUTER'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 4 Outer"* ]]
	[[ "$(uncoloured)" == *"FAIL 4   Inner"* ]]
}

@test "a group whose checks all skipped reports SKIP" {
	write script 'group "Outer" <<'"'"'OUTER'"'"'
	skip "Inner" "Needs a Mac."
OUTER'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"SKIP 0 Outer"* ]]
}

@test "a group's body expands its own variables, which the script exports" {
	write script 'export greeting=hello
group "Outer" <<'"'"'OUTER'"'"'
	check "Greets" "echo $greeting \"quoted\" '"'"'single'"'"'"
OUTER'

	run ./script

	[[ "$output" == *"hello quoted single"* ]]
}

@test "a group runs a script of its checks, and nests its rows under one summary" {
	write inner 'check "Inner" "true"'
	write script 'group "Outer" "./inner --verbose"'

	run ./script --skips-are-failures

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0   Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
}

@test "a group's script may use the long forms" {
	printf '#!/usr/bin/env bash\npreflight check "Inner" "false"\npreflight skip "Later" "Needs a Mac."\n' >inner
	chmod +x inner
	write script 'group "Outer" "./inner"'

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 1   Inner"* ]]
	[[ "$(uncoloured)" == *"SKIP -   Later"* ]]
}

@test "a script that fails runs no check, and fails as a row of its own" {
	write script 'check "Never" "touch ran"
echo "collecting"
exit 3'

	run ./script

	[ "$status" -eq 1 ]
	[ ! -e ran ]
	[[ "$output" == *"collecting"* ]]
	[[ "$(uncoloured)" == *"FAIL 3 ./script"* ]]
}

@test "a group's failing line fails the script before any check runs" {
	write script 'set -e
group "Outer" <<'"'"'OUTER'"'"'
	check "Never" "touch ran"
	false
	check "Missing" "true"
OUTER
check "After" "touch after"'

	run ./script

	[ "$status" -eq 1 ]
	[ ! -e ran ]
	[ ! -e after ]
}
