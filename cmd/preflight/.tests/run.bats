#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

setup_file() {
	build
}

setup() {
	isolate
	cd "${BATS_TEST_TMPDIR:?}"
}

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

@test "a skip is neither a pass nor a failure" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"SKIP - Later Needs a Mac."* ]]
	[[ "$output" != *"All checks passed"* ]]
	[[ "$output" == *"No checks failed"* ]]
}

@test "keeps a skip to one row however long the reason" {
	write script 'skip "Later" "$(printf "one\ntwo")"'

	run ./script

	[ "$(grep -c "one two" <<<"$output")" -eq 1 ]
}

@test "a skip fails a run told skips are failures, and nothing else does" {
	write script 'check "Ran" "true"; skip "Later" "Needs a Mac."'
	write passing 'check "Ran" "true"'

	run ./script --skips-are-failures
	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]

	run ./passing --skips-are-failures
	[ "$status" -eq 0 ]
}

@test "prints no summary for a script that declared nothing" {
	write script 'true'

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" != *"Summary"* ]]
}

@test "hands the script every argument, its own flags included" {
	write script 'echo "args: $*"; check "Yes" "true"'

	run ./script --fix --verbose "two words" --skips-are-failures

	[[ "$output" == *"args: --fix --verbose two words --skips-are-failures"* ]]
}

@test "keeps each check's output in a folder the summary names when a check fails" {
	write script 'check "Talks" "echo out; echo err >&2; false"'

	run ./script

	[ "$(cat preflight-*/001-talks/log)" == "$(printf 'out\nerr')" ]
	[[ "$output" == *"Each check's output is in "*"preflight-"* ]]
}

@test "removes the run's folder when the run passes, and names none" {
	write script 'check "Talks" "echo out"; skip "Later" "Needs a Mac."'

	run ./script
	[ "$status" -eq 0 ]
	[[ "$output" != *"output is in"* ]]

	run preflight check "Bare" "true"
	[ "$status" -eq 0 ]
	[[ "$output" != *"output is in"* ]]

	[ -z "$(ls -d preflight-* 2>/dev/null)" ]
}

@test "keeps the run's folder when a bare check fails or skips fail the run" {
	write script 'skip "Later" "Needs a Mac."'

	run preflight check "Bare" "false"
	run ./script --skips-are-failures

	[ "$(ls -d preflight-* | wc -l)" -eq 2 ]
}

@test "--fix runs only the fix commands, one at a time in the order declared" {
	write script 'group "Bash" <<'"'"'BASH'"'"'
	check "First" "echo check" \
		--fix "sleep 0.3; echo first >>order"
	check "Unfixable" "touch unfixable"
BASH
skip "Later" "Needs a Mac."
check "Second" "echo check" --fix "echo second >>order; exit 2"
check "Third" "echo check" --fix "echo third >>order"'

	run ./script --fix

	[ "$status" -eq 1 ]
	[ "$(cat order)" == "$(printf 'first\nsecond\nthird')" ]
	[ ! -e unfixable ]
	[[ "$(uncoloured)" == *"PASS 0   First sleep 0.3; echo first >>order"* ]]
	[[ "$(uncoloured)" == *"FAIL 2 Second"* ]]
	[[ "$output" != *"Unfixable"* ]]
	[[ "$output" != *"Later"* ]]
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

@test "Ctrl-C stops every check, still prints the summary, and dies of it" {
	interruptible
	write script 'check "Quick" "true"
check "Slow" "sleep 5; touch slow"
check "Stubborn" "trap \"\" INT; sleep 5; touch stubborn"
check "Own code" "trap \"exit 1\" INT; sleep 5"
check "After" "echo AFTER"'

	interrupt INT ./script
	sleep 5

	[ "$code" -eq 130 ]
	[ ! -e slow ]
	[ ! -e stubborn ]
	[[ "$(uncoloured "$(cat out)")" == *"PASS 0 Quick"*"STOP 130 Slow"*"STOP 130 Stubborn"*"STOP 130 Own code"* ]]
	[[ "$(cat out)" == *"Ctrl-C stopped the run"* ]]
	[[ "$(cat out)" == *"Each check's output is in "* ]]
	[ -n "$(ls -d preflight-*)" ]
	[[ "$(cat out)" != *$'\n'"AFTER"* ]]
}

@test "SIGTERM stops the run as Ctrl-C does" {
	write script 'check "Slow" "sleep 5; touch slow"'

	interrupt TERM ./script
	sleep 5

	[ "$code" -eq 143 ]
	[ ! -e slow ]
}

@test "Ctrl-C during a fix run leaves the fixers after it unrun" {
	interruptible
	write script 'check "Slow" "true" --fix "sleep 5"
check "Later" "true" --fix "touch later"'

	interrupt INT ./script --fix

	[ "$code" -eq 130 ]
	[ ! -e later ]
	[[ "$(uncoloured "$(cat out)")" == *"STOP 130 Later"* ]]
}

@test "Ctrl-C while the script is collecting stops it" {
	interruptible
	write script 'sleep 5; check "Never" "touch ran"'

	interrupt INT ./script

	[ "$code" -eq 130 ]
	[ ! -e ran ]
}

@test "stopping a bare check stops the command it runs" {
	preflight check "Slow" "sleep 2; touch finished" >out 2>&1 &
	local checker=$!
	sleep 1
	kill -TERM "$checker"
	wait "$checker" || true
	sleep 2

	[ ! -e finished ]
}

@test "a run whose output is piped prints no color" {
	write script 'check "Yes" "true"'

	run ./script

	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "a run on a terminal prints color unless NO_COLOR is set" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Yes" "true"'

	run script -qec ./inner /dev/null
	[[ "$output" == *$'\e[32mPASS'* ]]

	NO_COLOR=1 run script -qec ./inner /dev/null
	[[ "$output" == *"PASS 0 Yes"* ]]
	! grep -q $'\e\\[[0-9;]*m' <<<"$output"
}

@test "checks that run at once on a terminal get no input from it, and nothing stops them" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Raw" "script -qec true /dev/null"; check "Reads" "cat && [ ! -t 0 ]"'

	run timeout 30 script -qec ./inner /dev/null

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Raw"*"PASS 0 Reads"* ]]
}

@test "a check that runs alone on a terminal gets the terminal" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Fix" "true" --fix "[ -t 0 ] && stty -echo && stty echo"'

	run timeout 30 script -qec "./inner --fix" /dev/null
	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0 Fix"* ]]

	run timeout 30 script -qec 'preflight check "Bare" "[ -t 0 ] && stty -echo && stty echo"' /dev/null
	[ "$status" -eq 0 ]
}

@test "a terminal shows, under the check it waits on, what is done and what still runs" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Slow" "sleep 1"; check "Broken" "false"; check "Other" "sleep 2"'

	run script -qec ./inner /dev/null
	[[ "$(uncoloured)" == *"s · 1 of 3 done, 1 failed · running: Other"* ]]

	run ./inner
	[[ "$output" != *"running:"* ]]
}

@test "a terminal shows a failing check's output, and a passing one's only under --verbose" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Passes" "printf \"quiet %s\n\" pass"; check "Fails" "printf \"loud %s\n\" failure; false"'

	run script -qec ./inner /dev/null
	[[ "$output" == *"loud failure"* ]]
	[[ "$output" != *"quiet pass"* ]]

	run script -qec "./inner --verbose" /dev/null
	[[ "$output" == *"quiet pass"* ]]
}
