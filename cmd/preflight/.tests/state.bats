#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a check runs in the directory and environment of its declaration" {
	mkdir inside
	write script 'cd inside
export SETTING=declared
check "Where" "echo \"\$PWD \$SETTING\""
export SETTING=later'

	run ./script

	[[ "$output" == *"$BATS_TEST_TMPDIR/inside declared"* ]]
}

@test "a check's PWD is the directory it runs in, whatever PWD its declaration had" {
	mkdir inside
	write script 'cd inside; PWD=/elsewhere check "Where" "echo \"PWD is \$PWD\""'

	run ./script

	[[ "$output" == *"PWD is $(cd inside && pwd -P)"* ]]
}

@test "a check sees none of preflight's own names" {
	write script 'check "Clean" "[ -z \"\${BASH_ENV:-}\" ] && [ -z \"\${PREFLIGHT_GROUP:-}\" ] && [ -z \"\${PREFLIGHT_RUN:-}\" ] && ! declare -F check"'

	run ./script

	[ "$status" -eq 0 ]
}

@test "a check named check on PATH still runs in a check" {
	printf '#!/usr/bin/env bash\necho "the check on PATH"\n' >"$BATS_TEST_TMPDIR/check"
	chmod +x "$BATS_TEST_TMPDIR/check"
	write script 'check "Shadowed" "PATH=$PWD:\$PATH check"'

	run ./script

	[[ "$output" == *"the check on PATH"* ]]
}

@test "a script's own check function is refused" {
	write script 'check() { echo "the script'"'"'s check"; }
check "Mine" "true"'

	run ./script

	[[ "$output" == *"readonly function"* ]]
	[[ "$output" != *"the script's check"* ]]
}

@test "bash runs a preflight script by hand only as far as its first check" {
	write script 'set -e; check "Yes" "true"; touch reached'

	run -127 bash ./script

	[[ "$output" == *"check: command not found"* ]]
	[ ! -e reached ]
}

@test "a check runs without errexit and fails a pipeline as the shell does" {
	write script 'check "Carries on" "false; true"; check "Pipeline" "false | true"'

	run ./script

	[[ "$(uncoloured)" == *"PASS 0 Carries on"* ]]
	[[ "$(uncoloured)" == *"FAIL 1 Pipeline"* ]]
}

@test "a check that runs another preflight script keeps a summary of its own" {
	write inner 'check "Inner" "true"'
	write script 'check "Outer" "./inner"'

	run ./script

	[ "$status" -eq 0 ]
	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
}

@test "a bash script that tests PREFLIGHT_RUN hands itself to preflight run, from a check too" {
	printf '#!/usr/bin/env bash\nset -e\n[[ -n "${PREFLIGHT_RUN:-}" ]] || exec preflight run "$0" "$@"\n%s\n' 'check "Inner" "true"' >inner
	chmod +x inner
	write script 'check "Outer" "./inner"'

	run ./inner
	[ "$status" -eq 0 ]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]

	run ./script
	[ "$status" -eq 0 ]
	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
}

@test "a check runs with the functions, variables and options of the line that declares it" {
	printf 'greet() { echo "hello $1"; }\n' >lib
	write script 'source ./lib
secret="not exported"
shopt -s nullglob
check "Top" "greet top; echo \"\$secret\"; echo none*"
group "Group" <<'"'"'GROUP'"'"'
	check "Inner" "greet inner; echo \"\$secret\""
GROUP'

	run ./script --verbose

	[ "$status" -eq 0 ]
	[[ "$output" == *"hello top"$'\n'"not exported"$'\n'$'\n'* ]]
	[[ "$output" == *"hello inner"$'\n'"not exported"* ]]
}

@test "a sourced function still finds the files beside it in a check" {
	mkdir lib
	printf 'here() { cat "$(dirname "${BASH_SOURCE[0]}")/beside"; }\n' >lib/here
	echo "found beside" >lib/beside
	write script 'source lib/here
group "Group" <<'"'"'GROUP'"'"'
	check "Here" "here"
GROUP'

	run ./script --verbose

	[ "$status" -eq 0 ]
	[[ "$output" == *"found beside"* ]]
}

@test "a script under set -e with no functions of its own declares its checks" {
	write script 'set -e
group "Group" <<'"'"'GROUP'"'"'
	check "Inner" "true"
GROUP'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0   Inner"* ]]
}

@test "state sourced above the PREFLIGHT_RUN test reaches the checks" {
	printf 'greet() { echo "hello"; }\n' >lib
	printf '#!/usr/bin/env bash\nset -e\nsource ./lib\n[[ -n "${PREFLIGHT_RUN:-}" ]] || exec preflight run "$0" "$@"\n%s\n' 'check "Greet" "greet"' >script
	chmod +x script

	run ./script --verbose

	[ "$status" -eq 0 ]
	[[ "$output" == *"hello"* ]]
}

@test "a script that a check runs starts without the declaring line's state" {
	printf '#!/usr/bin/env bash\nset -e\n[[ -n "${PREFLIGHT_RUN:-}" ]] || exec preflight run "$0" "$@"\n%s\n' 'check "Inner" "! declare -F outer && [ -z \"\${secret:-}\" ]"' >inner
	chmod +x inner
	write script 'outer() { :; }
secret="not exported"
check "Outer" "./inner"'

	run ./script

	[ "$status" -eq 0 ]
	[ "$(grep -c "Summary" <<<"$output")" -eq 2 ]
}
