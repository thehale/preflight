#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a remote check runs on the far side and comes back as one row" {
	write script "check \"Far\" \"pwd\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"$FAR"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Far"* ]]
}

@test "a remote group's rows and logs come back nested under it" {
	write inner 'check "Inner" "echo from the far side; exit 3"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *$'\n==> Far: Inner echo from the far side; exit 3\n'* ]]
	[[ "$(uncoloured)" == *"FAIL 3   Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/001-inner/log)" == "from the far side" ]
	[ -z "$(ls "$FAR/.git/preflight/runs")" ]
}

@test "a remote group's command declares its rows as it would here" {
	printf '#!/usr/bin/env bash\npreflight check "Plain" "exit 3"\n' >plain
	chmod +x plain
	write script "group \"Script\" \"./plain\" --remote localhost:$FAR
group \"Inline\" 'check \"Inline\" \"exit 4\"' --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3   Plain"* ]]
	[[ "$(uncoloured)" == *"FAIL 4   Inline"* ]]
}

@test "a failure on the far side fails the group" {
	write inner 'check "Inner" "exit 3"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3   Inner"* ]]
}

@test "the far side takes the run's settings" {
	write inner 'skip "Inner" "Needs a Mac."'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}

@test "a remote group's script collects its own state on the far side" {
	write inner 'check "Inner" "! declare -F near && [ -z \"\${secret:-}\" ]"'
	write script "near() { :; }
secret=\"not exported\"
group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
}

@test "the far side runs its own --remote where it is" {
	write inner 'check "Again" "echo not forwarded" --remote localhost:/nowhere'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0   Again"* ]]
}

@test "a named destination is looked up in the environment" {
	write script 'check "Far" "pwd" --remote here'
	commit

	PREFLIGHT_REMOTE_HERE="localhost:$FAR" run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"$FAR"* ]]
}

@test "setup output stays out of the check's log" {
	write script "check \"Far\" \"echo checking; false\" --remote localhost:$FAR --remote-setup \"echo setting up\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/log)" == "checking" ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/setup.log)" == "setting up" ]
}

@test "a failed setup fails the check with an exit code of its own and says why" {
	write script "check \"Far\" \"echo never\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"remote setup exited 3"* ]]
	[[ "$output" == *"broken"* ]]
	[ ! -e "$TMPDIR"/preflight-*/001-far/log ]
}

@test "every check that shares a failed setup shows its log" {
	write script "check \"One\" \"true\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\"
check \"Two\" \"true\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 One"* ]]
	[[ "$(uncoloured)" == *"FAIL 125 Two"* ]]
	[ "$(grep -c '^broken$' <<<"$(uncoloured)")" -eq 2 ]
}

@test "a malformed address fails the check as a machine that was never reached" {
	write script 'check "Far" "echo never" --remote "localhost:"'
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"name a checkout on the far side"* ]]
	[[ "$output" != *$'\n'"never"$'\n'* ]]
}
